package gamefile

import (
	"os"
	"testing"
	"time"
)

// A bulletin reader may briefly have a handle open without FILE_SHARE_DELETE.
func TestBulletinReader(t *testing.T) {
	t.Chdir(t.TempDir())
	const path = "sherlock.bbs"
	if err := os.WriteFile(path, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	reader, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	closed := make(chan error, 1)
	go func() { time.Sleep(100 * time.Millisecond); closed <- reader.Close() }()
	err = Replace(path, []byte("new"), 0600)
	if closeErr := <-closed; closeErr != nil {
		t.Fatal(closeErr)
	}
	if err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "new" {
		t.Fatalf("got %q: %v", data, err)
	}
}
