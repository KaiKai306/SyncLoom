package main

import "testing"

func TestVersionConstants(t *testing.T) {
	if programVersion != "0.1.0-pre-alpha" || schemaVersion != "v0" || protocolVersion != "v0" {
		t.Fatalf("unexpected version tuple: %q, %q, %q", programVersion, schemaVersion, protocolVersion)
	}
}
