package main

import (
	"fmt"
	"os"
)

const (
	programVersion  = "0.1.0-pre-alpha"
	schemaVersion   = "v0"
	protocolVersion = "v0"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "version" {
		fmt.Printf("SyncLoom %s (schema %s, adapter protocol %s)\n", programVersion, schemaVersion, protocolVersion)
		return
	}

	fmt.Fprintln(os.Stderr, "usage: syncloom version")
	os.Exit(2)
}
