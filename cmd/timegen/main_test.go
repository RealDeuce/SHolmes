package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestTimegen(t *testing.T) {
	out := filepath.Join(t.TempDir(), "SHERLOCK.TIM")
	if err := run([]string{"../../times.def", out}); err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("../../sherlock.tim")
	if err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"../../case00.smp", out}); err == nil {
		t.Fatal("accepted invalid definition")
	}
	got, err := os.ReadFile(out)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatal("failed to preserve time file", err)
	}
}
