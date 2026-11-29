package main

import (
	"net"
	"strings"
	"testing"
)

func TestListenAddressFreeNamesATakenPort(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	err = listenAddressFree([]string{"-store", "s", "-listen", ln.Addr().String()})
	if err == nil || !strings.Contains(err.Error(), "is in use (another test run?)") {
		t.Fatalf("taken port: %v", err)
	}
	if err := listenAddressFree([]string{"-listen", "127.0.0.1:0"}); err != nil {
		t.Fatalf("port 0: %v", err)
	}
}
