package main

import "os"

func main() {
	os.Exit(run(os.Args[1:], storagePath(os.Getenv("TODO_FILE")), os.Stdout, os.Stderr))
}
