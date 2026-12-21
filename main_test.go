package main

import (
	"strings"
	"testing"
)

func TestVersionDefaultsToDev(t *testing.T) {
	var out strings.Builder
	if err := run([]string{"--version"}, &out); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != "dev\n" {
		t.Fatalf("got %q, want %q", got, "dev\n")
	}
}
