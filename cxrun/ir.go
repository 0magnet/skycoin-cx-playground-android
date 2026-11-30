package cxrun

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/skycoin/skycoin-cx/t1-cx-runtime-sandbox"
	cxast "github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	actions "github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	printer "github.com/skycoin/skycoin-cx/t4-cx-runtime-printer"
)

// ExecutorAuto runs a program on the vm when every function lowers to it and
// on the old executor otherwise, as cx --executor=auto and the cx build core
// (skycoin-cx t6-cx-runtime-core ExecutorRun) do.
const ExecutorAuto Executor = "auto"

// Serialize compiles the .cx files in files, entry first, as RunWith does and
// returns the program serialized with its memory, uncompressed: the bytes
// that cx build appends to its core. Compiler messages go to the error.
func Serialize(files map[string][]byte, entry string) ([]byte, error) {
	var msgs bytes.Buffer
	var program []byte
	err := compileWith(files, entry, Options{}, nil, &msgs, func() error {
		var err error
		program, err = cxast.CXProgramSerialize(actions.AST, true, nil)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("%w\n%s", err, msgs.Bytes())
	}
	return program, nil
}

// RunIRWith loads a program that Serialize made and runs it on executor, with
// no parser involved. The compiler state is reset first, which registers the
// opcodes, the app package among them, in the order Serialize saw them.
func RunIRWith(program []byte, executor Executor, opts Options, h Host, out io.Writer) (elapsed time.Duration, err error) {
	runMu.Lock()
	defer runMu.Unlock()
	restore, err := captureOutput(out, opts.Stderr)
	if err != nil {
		return 0, err
	}
	defer restore()
	host, cmds, modelRequest = h, cmds[:0], opts.ModelRequest
	defer func() { host, modelRequest = nil, nil; netRunStop() }()
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("cx panic: %v", r)
		}
	}()

	resetCompiler()
	prgrm, err := cxast.Deserialize(program, nil)
	if err != nil {
		return 0, err
	}
	printer.CompileErrorsRegister(prgrm)
	actions.AST = prgrm
	stdin := opts.Stdin
	if stdin == nil {
		stdin = strings.NewReader("")
	}
	prgrm.ProgramStdinInit(stdin)
	// The serialized program carries the libraries enabled when it was
	// built. The run decides instead.
	if prgrm.ProgramLibrariesEnabled, err = librariesEnabled(opts.Libraries); err != nil {
		return 0, err
	}
	if opts.Dir != "" {
		fileSystem, fileError := sandbox.FileSystemOsOpen(opts.Dir)
		if fileError != nil {
			return 0, errors.New(fileError.FileErrorMessage)
		}
		defer sandbox.FileSystemClose(fileSystem)
		prgrm.ProgramFileSystem = fileSystem
	}
	if err := netRunStart(opts); err != nil {
		return 0, err
	}
	return runCompiledOn(executor, opts.Args)
}
