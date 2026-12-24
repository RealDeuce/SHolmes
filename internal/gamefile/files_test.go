package gamefile

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// Each BBS node is a separate process. A goroutine-only test would
// exercise the mutex without ever contending on the OS lock.
func TestPlayerLock(t *testing.T) {
	if want := os.Getenv("SHERLOCK_LOCK_PROBE"); want != "" {
		f, err := tryLock()
		if err != nil {
			t.Fatal(err)
		}
		if f != nil {
			defer f.Close()
		}
		if (f == nil) != (want == "busy") {
			t.Fatalf("expected %s, acquired=%t", want, f != nil)
		}
		return
	}
	t.Chdir(t.TempDir())
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	probe := func(want string) {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, exe, "-test.run=^TestPlayerLock$")
		cmd.Env = append(os.Environ(), "SHERLOCK_LOCK_PROBE="+want)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("lock probe %s: %v\n%s", want, err, out)
		}
	}
	if err := WithPlayers(func() error {
		probe("busy")
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	probe("available")
}

func TestReplace(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "SHERLOCK.PLR")
	for _, data := range [][]byte{bytes.Repeat([]byte{'x'}, 348), make([]byte, 174), nil} {
		if err := Replace(path, data, 0600); err != nil {
			t.Fatal(err)
		}
		if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, data) {
			t.Errorf("after replace got %d bytes, want %d, error %v", len(got), len(data), err)
		}
	}
	// A non-empty directory cannot be replaced by a regular file.
	target := filepath.Join(dir, "blocked")
	if err := os.Mkdir(target, 0700); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(target, "keep")
	if err := os.WriteFile(marker, []byte("unchanged"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Replace(target, []byte("data"), 0600); err == nil {
		t.Error("replaced directory")
	}
	if b, err := os.ReadFile(marker); err != nil || string(b) != "unchanged" {
		t.Errorf("destination damaged: %q %v", b, err)
	}
	if files, err := filepath.Glob(filepath.Join(dir, ".sherlock-*")); err != nil || len(files) > 0 {
		t.Errorf("left temporary files %v: %v", files, err)
	}
}
