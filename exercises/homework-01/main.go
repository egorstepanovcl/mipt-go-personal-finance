package main

import (
	"fmt"
	"os"
	"runtime"
)

func main() {
	username := os.Getenv("USERNAME")
	if username == "" {
		username = os.Getenv("USER")
	}
	if username == "" {
		username = "not set (USERNAME and USER are empty)"
	}

	fmt.Printf("User: %s\n", username)
	fmt.Printf("CLI arguments: %q\n", os.Args[1:])
	fmt.Printf("Go version: %s\n", runtime.Version())
}
