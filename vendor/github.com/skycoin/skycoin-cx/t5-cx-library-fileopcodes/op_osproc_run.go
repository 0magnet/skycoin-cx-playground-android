//go:build !nocxos

package fileopcodes

import (
	"bytes"
	"errors"
	"math"
	"os"
	"os/exec"
	"syscall"
	"time"
	"unsafe"

	stringpool "github.com/skycoin/skycoin-cx/t2-cx-core-stringpool"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// OpOsprocRun is osproc.Run(command str, maxSize i32, timeoutMs i32, dir str)
// (runError i32, exitCode i32, output str): runs command in dir and returns
// its standard output and standard error together.
// VIOLATION STRHOT-137: B, the command words and directory to exec.Command as views of pool bytes, #412.
// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsprocRun(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	var runError int32 = OsprocRunSuccess

	pool := OsprocLibrary.OsprocLibraryCallPoolReset()
	words, closed := osprocCommandSplit(pool, inputs[0].StrBytesGet(prgrm), OsprocLibrary.OsprocLibraryCommandWords[:0])
	OsprocLibrary.OsprocLibraryCommandWords = words
	if !closed || len(words) == 0 {
		runError = OsprocRunEmptyCommand
		if !closed {
			runError = OsprocRunStartFailed
		}
		outputs[0].I32Set(prgrm, runError)
		outputs[1].I32Set(prgrm, 0)
		outputs[2].StrBytesSet(prgrm, nil)
		return
	}
	dir := pool.StringPoolBytes(pool.StringPoolIntern(inputs[3].StrBytesGet(prgrm)))
	args := make([]string, len(words))
	for i, word := range words {
		text := pool.StringPoolBytes(word)
		args[i] = unsafe.String(unsafe.SliceData(text), len(text))
	}

	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = unsafe.String(unsafe.SliceData(dir), len(dir))
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	var cmdError int32 = 0

	timeoutMs := inputs[2].I32Get(prgrm)
	timeout := time.Duration(math.MaxInt64)
	if timeoutMs > 0 {
		timeout = time.Duration(timeoutMs) * time.Millisecond
	}

	if err := cmd.Start(); err != nil {
		runError = OsprocRunStartFailed
	} else {
		done := make(chan error)
		go func() { done <- cmd.Wait() }()

		select {
		case <-time.After(timeout):
			if killError := cmd.Process.Kill(); killError != nil && !errors.Is(killError, os.ErrProcessDone) {
				runError = OsprocRunWaitFailed
			} else {
				runError = OsprocRunTimeout
			}
		case err := <-done:
			if err != nil {
				if exiterr, ok := err.(*exec.ExitError); ok {
					// WaitStatus has ExitStatus on both Unix and Windows.
					if status, ok := exiterr.Sys().(syscall.WaitStatus); ok {
						cmdError = int32(status.ExitStatus())
					}
				} else {
					runError = OsprocRunWaitFailed
				}
			}
		}
	}

	stdOutBytes := out.Bytes()
	maxSize := inputs[1].I32Get(prgrm)
	if (maxSize > 0) && (len(stdOutBytes) > int(maxSize)) {
		stdOutBytes = stdOutBytes[0:maxSize]
	}

	outputs[0].I32Set(prgrm, runError)
	outputs[1].I32Set(prgrm, cmdError)
	outputs[2].StrBytesSet(prgrm, stdOutBytes)
}

// osprocCommandSplit splits a osproc.Run command into words at spaces, tabs and
// line ends, interns each in pool and appends its Gid to words. Single or
// double quotes group a word. Backslashes are literal, so Windows paths need
// no escaping. No shell runs, so there are no variables, globs or pipes. It
// returns false for an unterminated quote.
func osprocCommandSplit(pool *stringpool.StringPool, command []byte, words []stringpool.StringGid) ([]stringpool.StringGid, bool) {
	var word []byte
	inWord := false
	var quote byte
	for _, c := range command {
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			} else {
				word = append(word, c)
			}
		case c == '\'' || c == '"':
			if !inWord {
				word = pool.StringPoolArenaFree()
			}
			quote = c
			inWord = true
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			if inWord {
				words = append(words, pool.StringPoolIntern(word))
				inWord = false
			}
		default:
			if !inWord {
				word = pool.StringPoolArenaFree()
			}
			word = append(word, c)
			inWord = true
		}
	}
	if quote != 0 {
		return words, false
	}
	if inWord {
		words = append(words, pool.StringPoolIntern(word))
	}
	return words, true
}
