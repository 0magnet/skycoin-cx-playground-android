// Package cxrun compiles and runs CX programs one after another in the same
// process and gives them the "app" package: a display list, an event queue
// and the soft keyboard, implemented by a Host.
package cxrun

import (
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	packages "github.com/skycoin/skycoin-cx/t0-cx-core-syspackages"
	constants "github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	"github.com/skycoin/skycoin-cx/t1-cx-runtime-sandbox"
	"github.com/skycoin/skycoin-cx/t2-cx-core-environment"
	cxast "github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	actions "github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	cxnet "github.com/skycoin/skycoin-cx/t4-cx-library-netopcodes"
	cxos "github.com/skycoin/skycoin-cx/t5-cx-library-fileopcodes"
	cxinit "github.com/skycoin/skycoin-cx/t7-cx-runtime-libraries"
	cxparsing "github.com/skycoin/skycoin-cx/t9-cx-compiler-parsing"
)

// Event kinds seen by CX through app.PollEvent.
const (
	EvNone = iota
	EvTouchDown
	EvTouchMove
	EvTouchUp
	EvKey
	EvResize
)

// Codes of EvKey events for keys that have no rune.
const (
	KeyBackspace = 8
	KeyEnter     = 10
)

// Event is one input event, in pixels relative to the program's canvas.
type Event struct {
	Kind int
	X, Y float32
	Code int32
}

// Cmd kinds in a display list.
const (
	CmdClear = iota
	CmdRect
	CmdCircle
	CmdLine
	CmdTri
	CmdText
)

// Cmd is one drawing command. Coordinates are canvas pixels.
type Cmd struct {
	Kind       int
	P          [6]float32
	Width      float32
	Text       string
	R, G, B, A float32
}

// Host is what a running program draws to and reads input from.
type Host interface {
	// Size is the canvas size in pixels.
	Size() (w, h int)
	// Frame shows the display list and returns once it is on screen.
	Frame(cmds []Cmd)
	// PollEvent returns the next queued event.
	PollEvent() (Event, bool)
	// Keyboard shows or hides the soft keyboard.
	Keyboard(show bool)
	// ShouldClose reports that the user asked to leave the program.
	ShouldClose() bool
	// CellSize is the size in pixels of one character of the monospaced
	// app font, the cell of a terminal grid.
	CellSize() (w, h float32)
}

var (
	runMu sync.Mutex
	host  Host
	cmds  []Cmd
)

func init() {
	packages.DefaultPackages = append(packages.DefaultPackages, "app")
	actions.ConstantsInit()
	cxos.ConstantsInit(actions.ConstI32Add)
	cxnet.ConstantsInit(actions.ConstI32Add)
	resetCompiler()
}

// resetCompiler starts from a new program with every native registered again,
// the way skycoin-cx's own tests run many programs in one process. The last
// program leaves its memory to the next, so a load does not allocate the heap
// cap again.
func resetCompiler() {
	cxast.ProgramMemoryRelease(actions.AST)
	// The natives get the current file as their declaration site, and the
	// last file of the previous program is not a file of this one.
	actions.CurrentFile, actions.LineNo = cxast.SourceFileGidNil, 0
	actions.AST = cxinit.ProgramMake()
	cxinit.PackagesRegister(actions.AST)
	register(actions.AST)
	cxast.NativeFunctionHost = hostNativeFunction
	exit, _ := cxast.NativeNames.NativeNameIndexText("os.Exit")
	cxast.OpcodeDispatch = hostDispatch(cxast.OpcodeDispatch, exit.NativeNameEntryCode)
	environment.FoundCompileErrors = false
	actions.LineNo = 0
	actions.TemporaryVariableCounter = 0
}

// ErrCompile is returned when the sources do not compile. The compiler's
// messages are in the output.
var ErrCompile = errors.New("compilation failed")

// ErrRuntime is returned when the program stops on a runtime error, which is
// in the output.
var ErrRuntime = errors.New("runtime error")

var errNetRecordAndReplay = errors.New("NetRecord and NetReplay cannot both be set")

// Run compiles the .cx files in files, entry first, and runs main on the old
// executor. Program output, including compiler errors, is written to out.
// Only one program runs at a time.
func Run(files map[string][]byte, entry string, h Host, out io.Writer) error {
	_, err := RunOn(files, entry, ExecutorOld, h, out)
	return err
}

// Options are the optional settings of a run.
type Options struct {
	// Args is the program's os.Args, as the ++ arguments of cx.
	Args []string
	// Dir is the sandbox root that the program's file operations resolve
	// against. Empty leaves the program without one.
	Dir string
	// Stderr receives the program's standard error. Nil sends it to the
	// output with standard output.
	Stderr io.Writer
	// Libraries names the system libraries the program may call, from
	// LibrariesAll. A call into another one stops the program with
	// CX_RUNTIME_LIBRARY_DISABLED.
	Libraries []string
	// NetRecord writes every net update of the run to this replay record,
	// as cx --net-record. NetReplay runs from such a record and opens no
	// socket, as cx --net-replay. See docs/Networking.md of skycoin-cx.
	NetRecord, NetReplay string
	// ProgramFile receives each file a loader program hands over with
	// app.ProgramFile, see docs/ProgramDistribution.md. Nil refuses them.
	ProgramFile func(path string, data []byte) bool
	// ProgramSigner answers app.ProgramSigner: whether the program a loader
	// verified, signed by key in hex, may run. trusted says the key is in the
	// loader's trusted list. Nil runs trusted keys only (D27).
	ProgramSigner func(key string, trusted bool) bool
	// ModelRequest answers app.ModelRequest with the status and reply of one
	// model request. Nil answers status 0.
	ModelRequest func(body string) (status int32, reply string)
	// Stdin is what os.InputLineRead and read() take lines from. Nil gives
	// the program an empty input.
	Stdin io.Reader
}

// RunWith is Run with options.
func RunWith(files map[string][]byte, entry string, opts Options, h Host, out io.Writer) error {
	_, err := runOn(files, entry, ExecutorOld, opts, h, out)
	return err
}

// RunOn is Run on executor. It returns how long main ran, compile time
// excluded. h may be nil for a program that does not use the app package.
func RunOn(files map[string][]byte, entry string, executor Executor, h Host, out io.Writer) (elapsed time.Duration, err error) {
	return runOn(files, entry, executor, Options{}, h, out)
}

func runOn(files map[string][]byte, entry string, executor Executor, opts Options, h Host, out io.Writer) (elapsed time.Duration, err error) {
	err = compileWith(files, entry, opts, h, out, func() error {
		if err := netRunStart(opts); err != nil {
			return err
		}
		elapsed, err = runCompiledOn(executor, opts.Args)
		return err
	})
	return elapsed, err
}

// compileWith compiles the .cx files in files, entry first, into actions.AST
// with output going to out, and then calls then.
func compileWith(files map[string][]byte, entry string, opts Options, h Host, out io.Writer, then func() error) (err error) {
	runMu.Lock()
	defer runMu.Unlock()

	names := make([]string, 0, len(files))
	for n := range files {
		if strings.HasSuffix(n, ".cx") && n != entry {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	if _, ok := files[entry]; ok {
		names = append([]string{entry}, names...)
	}
	if len(names) == 0 {
		return errors.New("no .cx files")
	}
	srcs := make([]string, len(names))
	for i, n := range names {
		srcs[i] = string(files[n])
	}

	restore, err := captureOutput(out, opts.Stderr)
	if err != nil {
		return err
	}
	defer restore()

	host, cmds, programFile, programSigner, modelRequest = h, cmds[:0], opts.ProgramFile, opts.ProgramSigner, opts.ModelRequest
	defer func() { host, programFile, programSigner, modelRequest = nil, nil, nil, nil; netRunStop() }()
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("cx panic: %v", r)
		}
	}()

	resetCompiler()
	stdin := opts.Stdin
	if stdin == nil {
		stdin = strings.NewReader("")
	}
	actions.AST.ProgramStdinInit(stdin)
	if opts.Dir != "" {
		fileSystem, fileError := sandbox.FileSystemOsOpen(opts.Dir)
		if fileError != nil {
			return errors.New(fileError.FileErrorMessage)
		}
		defer sandbox.FileSystemClose(fileSystem)
		actions.AST.ProgramFileSystem = fileSystem
	}
	if err := cxparsing.SourceStringsParse(srcs, names); err != nil {
		return ErrCompile
	}
	if _, err := actions.AST.FunctionGet(actions.AST.CXProgramNameIntern(constants.MainFunction), actions.AST.CxIrState.CxIrStateNameMain); err != nil {
		return errors.New("no main function in package main")
	}
	if err := cxparsing.SysInitFunctionAdd(actions.AST); err != nil {
		return err
	}
	if actions.AST.ProgramLibrariesEnabled, err = librariesEnabled(opts.Libraries); err != nil {
		return err
	}
	return then()
}

// captureOutput sends os.Stdout to out, and os.Stderr to stderr or to out
// when stderr is nil, until restore is called. CX prints with fmt.Println
// and compile errors and warnings go to os.Stderr.
func captureOutput(out, stderr io.Writer) (restore func(), err error) {
	oldOut, oldErr := os.Stdout, os.Stderr
	var closers []func()
	pipe := func(dst io.Writer) (*os.File, error) {
		r, w, err := os.Pipe()
		if err != nil {
			return nil, err
		}
		done := make(chan struct{})
		go func() {
			io.Copy(dst, r)
			close(done)
		}()
		closers = append(closers, func() { w.Close(); <-done; r.Close() })
		return w, nil
	}
	w, err := pipe(out)
	if err != nil {
		return nil, err
	}
	wErr := w
	if stderr != nil {
		if wErr, err = pipe(stderr); err != nil {
			closers[0]()
			return nil, err
		}
	}
	os.Stdout, os.Stderr = w, wErr
	return func() {
		os.Stdout, os.Stderr = oldOut, oldErr
		for _, c := range closers {
			c()
		}
	}, nil
}
