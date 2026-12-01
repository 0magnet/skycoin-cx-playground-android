package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	data, err := os.ReadFile("words.txt")
	if err != nil {
		fmt.Println("no words")
		return
	}
	longest := ""
	count := 0
	for _, w := range strings.Fields(string(data)) {
		count++
		if len(w) > len(longest) {
			longest = w
		}
	}
	fmt.Printf("words %d\n", count)
	fmt.Printf("longest %s\n", longest)
}
