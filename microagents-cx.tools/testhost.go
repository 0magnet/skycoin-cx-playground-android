// testhost does the host work that the CX test runner, run-tests.cx, cannot
// do in CX yet. CX can neither create a directory nor list one, os.Run
// mixes a command's stdout with its stderr, and os.Run waits for its
// command, so a server cannot be left running beside it.
//
//	testhost clean -dir D
//	testhost unpack -from FOLDER/NAME -to D [-part P]
//	testhost copy -from F -to G [-missing-removes]
//	testhost run [-dir D] [-stdout F] [-stderr F] [-stub FLAGS] [-serve FLAGS -log F] -- COMMAND...
package main

import (
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func testhostMain() {
	if len(os.Args) < 2 {
		testhostUsage()
	}
	var err error
	switch os.Args[1] {
	case "clean":
		err = testhostClean(os.Args[2:])
	case "unpack":
		err = testhostUnpack(os.Args[2:])
	case "copy":
		err = testhostCopy(os.Args[2:])
	case "run":
		err = testhostRun(os.Args[2:])
	default:
		testhostUsage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "testhost:", err)
		os.Exit(1)
	}
}

func testhostUsage() {
	fmt.Fprintln(os.Stderr, "usage: testhost clean|unpack|copy|run [flags]")
	os.Exit(2)
}

// testhostClean empties the directory D, creating it when missing.
func testhostClean(args []string) error {
	flags := flag.NewFlagSet("clean", flag.ExitOnError)
	dir := flags.String("dir", "", "directory to empty")
	flags.Parse(args)
	if *dir == "" {
		return errors.New("clean needs -dir")
	}
	if err := os.RemoveAll(*dir); err != nil {
		return err
	}
	return os.MkdirAll(*dir, 0o755)
}

// testFilePath turns the part of a flat test file name after its test name
// into the path it has in the run directory: "spiffs+config+SOUL.md"
// becomes "spiffs/config/SOUL.md".
func testFilePath(part string) string {
	return filepath.FromSlash(strings.ReplaceAll(part, "+", "/"))
}

// testFilesUnpack copies the files of the test prefix, FOLDER/NAME, whose
// part after "NAME." starts with only into dst, rebuilding the folders that
// the + in their names stand for. It returns the paths it wrote below dst.
func testFilesUnpack(prefix, dst, only string) ([]string, error) {
	folder, name := filepath.Dir(prefix), filepath.Base(prefix)+"."
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil, err
	}
	var written []string
	for _, e := range entries {
		part, found := strings.CutPrefix(e.Name(), name)
		if !found || e.IsDir() || !strings.HasPrefix(part, only) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(folder, e.Name()))
		if err != nil {
			return nil, err
		}
		rel := testFilePath(part)
		target := filepath.Join(dst, rel)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			return nil, err
		}
		written = append(written, rel)
	}
	return written, os.MkdirAll(dst, 0o755)
}

func testhostUnpack(args []string) error {
	flags := flag.NewFlagSet("unpack", flag.ExitOnError)
	from := flags.String("from", "", "FOLDER/NAME, the flat files FOLDER/NAME.* of a test")
	to := flags.String("to", "", "directory that receives them")
	part := flags.String("part", "", "only the files whose part after NAME. starts with this")
	flags.Parse(args)
	if *from == "" || *to == "" {
		return errors.New("unpack needs -from and -to")
	}
	_, err := testFilesUnpack(*from, *to, *part)
	return err
}

func testhostCopy(args []string) error {
	flags := flag.NewFlagSet("copy", flag.ExitOnError)
	from := flags.String("from", "", "file to copy")
	to := flags.String("to", "", "file to write")
	missingRemoves := flags.Bool("missing-removes", false, "when -from does not exist, remove -to instead of failing")
	flags.Parse(args)
	data, err := os.ReadFile(*from)
	if errors.Is(err, os.ErrNotExist) && *missingRemoves {
		if err := os.Remove(*to); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	if err != nil {
		return err
	}
	return os.WriteFile(*to, data, 0o644)
}

// testhostServer is a backendstore stub or serve that testhost run started
// as a child process.
type testhostServer struct {
	cmd    *exec.Cmd
	url    string
	exited chan error
}

func testhostServerStart(args []string, stderrPath string) (*testhostServer, error) {
	if err := listenAddressFree(args); err != nil {
		return nil, err
	}
	self, err := os.Executable()
	if err != nil {
		return nil, err
	}
	addressDir, err := os.MkdirTemp("", "testhost-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(addressDir)
	addressFile := filepath.Join(addressDir, "url")
	cmd := exec.Command(self, append(args, "-address-file", addressFile)...)
	cmd.Args[0] = "backendstore"
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	if stderrPath != "" {
		log, err := os.Create(stderrPath)
		if err != nil {
			return nil, err
		}
		defer log.Close()
		cmd.Stderr = log
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	for deadline := time.Now().Add(30 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		select {
		case err := <-exited:
			return nil, fmt.Errorf("backendstore %s exited before it listened: %v%s", args[0], err, logTail(stderrPath))
		default:
		}
		if data, err := os.ReadFile(addressFile); err == nil && len(data) > 0 {
			return &testhostServer{cmd: cmd, url: strings.TrimSpace(string(data)), exited: exited}, nil
		}
	}
	cmd.Process.Kill()
	<-exited
	return nil, fmt.Errorf("backendstore %s did not listen in 30 s", args[0])
}

// listenAddressFree fails when the -listen address of a server is taken, so
// that two test runs on one host, which both record on 127.0.0.1:18080, say
// so instead of a server that exits at once.
func listenAddressFree(args []string) error {
	for i := 0; i+1 < len(args); i++ {
		if args[i] != "-listen" || strings.HasSuffix(args[i+1], ":0") {
			continue
		}
		ln, err := net.Listen("tcp", args[i+1])
		if err != nil {
			return fmt.Errorf("port %s is in use (another test run?): %v", args[i+1], err)
		}
		ln.Close()
	}
	return nil
}

// logTail returns the stderr a server wrote to path, for an error message.
func logTail(path string) string {
	if path == "" {
		return ""
	}
	data, err := os.ReadFile(path)
	if err != nil || len(data) == 0 {
		return ""
	}
	return "\n" + strings.TrimSpace(string(data))
}

// stop asks the server to stop and returns its exit code.
func (s *testhostServer) stop() int {
	if err := runStop([]string{"-url", s.url}); err != nil {
		s.cmd.Process.Kill()
	}
	if err := <-s.exited; err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return exitErr.ExitCode()
		}
		return -1
	}
	return 0
}

// testhostRun runs a command in -dir with its stdout and stderr in files,
// and prints "exit N store S misses M": the command's exit code, the exit
// code of the store that -serve started for it and the replay misses that
// store logged. {url} in the command is the store's URL, and {stub} in
// -serve is the URL of the stub that -stub started.
func testhostRun(args []string) error {
	flags := flag.NewFlagSet("run", flag.ExitOnError)
	dir := flags.String("dir", ".", "directory the command runs in")
	stdoutPath := flags.String("stdout", os.DevNull, "file that receives the command's stdout")
	stderrPath := flags.String("stderr", os.DevNull, "file that receives the command's stderr")
	stubFlags := flags.String("stub", "", "flags of a backendstore stub to start first")
	serveFlags := flags.String("serve", "", "flags of a backendstore serve to start before the command")
	logPath := flags.String("log", "", "file that receives the stderr of the serve")
	flags.Parse(args)
	command := flags.Args()
	if len(command) == 0 {
		return errors.New("run needs a command after --")
	}

	var servers []*testhostServer
	start := func(args []string, log string) (string, error) {
		server, err := testhostServerStart(args, log)
		if err != nil {
			return "", err
		}
		servers = append(servers, server)
		return server.url, nil
	}
	// stopAll stops the serve, then the stub, and returns the exit code of
	// the serve.
	stopAll := func() int {
		status := 0
		for i := len(servers) - 1; i >= 0; i-- {
			if code := servers[i].stop(); i == len(servers)-1 && *serveFlags != "" {
				status = code
			}
		}
		return status
	}

	stubURL := ""
	if *stubFlags != "" {
		url, err := start(append([]string{"stub"}, strings.Fields(*stubFlags)...), "")
		if err != nil {
			return err
		}
		stubURL = url
	}
	storeURL := ""
	if *serveFlags != "" {
		serveArgs := strings.Fields(strings.ReplaceAll(*serveFlags, "{stub}", stubURL))
		url, err := start(append([]string{"serve"}, serveArgs...), *logPath)
		if err != nil {
			stopAll()
			return err
		}
		storeURL = url
	}
	for i := range command {
		command[i] = strings.ReplaceAll(command[i], "{url}", storeURL)
	}
	exitCode, err := testhostCommandRun(*dir, *stdoutPath, *stderrPath, command)
	storeStatus := stopAll()
	if err != nil {
		return err
	}
	misses := 0
	if *logPath != "" {
		if log, err := os.ReadFile(*logPath); err == nil {
			misses = strings.Count(string(log), "replay miss")
		}
	}
	fmt.Printf("exit %d store %d misses %d\n", exitCode, storeStatus, misses)
	return nil
}

func testhostCommandRun(dir, stdoutPath, stderrPath string, command []string) (int, error) {
	stdout, err := os.Create(stdoutPath)
	if err != nil {
		return 0, err
	}
	defer stdout.Close()
	stderr, err := os.Create(stderrPath)
	if err != nil {
		return 0, err
	}
	defer stderr.Close()
	cmd := exec.Command(command[0], command[1:]...)
	cmd.Dir = dir
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	err = cmd.Run()
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode(), nil
	}
	if err != nil {
		return 127, nil
	}
	return 0, nil
}
