// Command microagents-cx.tools holds the host tools of the micro agent
// rig in one binary: backendstore, testgen, portlayout, codingbench and
// testhost. It runs the tool its file is named after, so a copy named
// build/backendstore is backendstore, or the tool named by its first
// argument:
//
//	go run . backendstore stub
//	go build -o build/backendstore . && build/backendstore stub
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var tools = map[string]func(){
	"backendstore": backendstoreMain,
	"codingbench":  codingbenchMain,
	"portlayout":   portlayoutMain,
	"testgen":      testgenMain,
	"testhost":     testhostMain,
}

func main() {
	name := strings.TrimSuffix(filepath.Base(os.Args[0]), ".exe")
	if tool, ok := tools[name]; ok {
		tool()
		return
	}
	if len(os.Args) > 1 {
		if tool, ok := tools[os.Args[1]]; ok {
			os.Args = os.Args[1:]
			tool()
			return
		}
	}
	fmt.Fprintln(os.Stderr, "usage: microagents-cx.tools backendstore|codingbench|portlayout|testgen|testhost [arguments]")
	os.Exit(2)
}
