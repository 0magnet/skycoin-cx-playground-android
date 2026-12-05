package cxrun

import (
	"bytes"
	"io"
	"strings"
	"testing"
	"time"
)

const modelRequestProgram = `package main

import "sys/app"
import "sys/os"

func main() {
	var line [64]ui8
	var length i32 = os.InputLineRead(line)
	for length >= 0 {
		printf("line %d\n", length)
		status, reply := app.ModelRequest("{\"n\":1}")
		printf("status %d reply %s\n", status, reply)
		length = os.InputLineRead(line)
	}
	printf("end\n")
}
`

// TestModelRequestAndStdin runs a program that reads its input line by line
// and makes one model request per line, and checks that its output arrives
// while it waits for the next line.
func TestFunctionalModelRequestAndStdin(t *testing.T) {
	input, inputWriter := io.Pipe()
	output := &lockedBuffer{}
	var bodies []string
	opts := Options{
		Libraries: LibrariesAll(),
		Stdin:     input,
		ModelRequest: func(body string) (int32, string) {
			bodies = append(bodies, body)
			return 200, "ok"
		},
	}
	done := make(chan error, 1)
	go func() {
		done <- RunWith(map[string][]byte{"main.cx": []byte(modelRequestProgram)}, "main.cx", opts, nil, output)
	}()
	go io.WriteString(inputWriter, "hello\n")
	deadline := time.Now().Add(10 * time.Second)
	for !strings.Contains(output.String(), "status 200 reply ok") {
		select {
		case err := <-done:
			t.Fatalf("ended before the reply: %v %q", err, output.String())
		default:
		}
		if time.Now().After(deadline) {
			t.Fatalf("no reply before the next line, output %q", output.String())
		}
		time.Sleep(10 * time.Millisecond)
	}
	inputWriter.Close()
	if err := <-done; err != nil {
		t.Fatal(err, output.String())
	}
	if want := "line 5\nstatus 200 reply ok\nend\n"; output.String() != want {
		t.Fatalf("output %q, want %q", output.String(), want)
	}
	if len(bodies) != 1 || bodies[0] != `{"n":1}` {
		t.Fatalf("bodies %q", bodies)
	}

	output.Reset()
	if err := RunWith(map[string][]byte{"main.cx": []byte(modelRequestProgram)}, "main.cx", Options{Libraries: LibrariesAll()}, nil, output); err != nil {
		t.Fatal(err)
	}
	if output.String() != "end\n" {
		t.Fatalf("a run without Stdin read %q", output.String())
	}
}

type lockedBuffer struct {
	mutex  chan struct{}
	buffer bytes.Buffer
}

func (b *lockedBuffer) lock() {
	if b.mutex == nil {
		b.mutex = make(chan struct{}, 1)
	}
	b.mutex <- struct{}{}
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.lock()
	defer func() { <-b.mutex }()
	return b.buffer.Write(p)
}

func (b *lockedBuffer) String() string {
	b.lock()
	defer func() { <-b.mutex }()
	return b.buffer.String()
}

func (b *lockedBuffer) Reset() {
	b.lock()
	defer func() { <-b.mutex }()
	b.buffer.Reset()
}
