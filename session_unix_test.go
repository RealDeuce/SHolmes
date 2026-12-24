//go:build unix

package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	od "github.com/RealDeuce/OpenDoors/v6/go/opendoors"
)

// OpenDoors owns one native session per process. Give each child a real
// inherited socket, a private working directory and a DOOR32 launcher.
func TestDoor32(t *testing.T) {
	if mode := os.Getenv("SHERLOCK_DOOR_TEST"); mode != "" {
		err := run([]string{"1", "."})
		if mode == "drop" && errors.Is(err, od.ErrSessionEnded) {
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		return
	}
	if testing.Short() {
		t.Skip("native door sessions")
	}
	for _, mode := range []string{"solve", "drop"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			writeFile(t, filepath.Join(dir, "case01.shl"), readFile(t, "case01.shl"))
			writeFile(t, filepath.Join(dir, "sherlock.cfg"), []byte("Test BBS\nbook.doc\ntop.bbs\nOperator\nSecret\n"))
			writeFile(t, filepath.Join(dir, "door32.sys"), []byte("2\n3\n38400\nTest\n7\nFixture Player\nAlias\n50\n100\n1\n1\n"))
			// Exercise the distributed time controls with a level 50 caller.
			writeFile(t, filepath.Join(dir, "sherlock.tim"), readFile(t, "sherlock.tim"))
			syscall.ForkLock.RLock()
			pair, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
			if err == nil {
				syscall.CloseOnExec(pair[0])
				syscall.CloseOnExec(pair[1])
			}
			syscall.ForkLock.RUnlock()
			if err != nil {
				t.Fatal(err)
			}
			peer := os.NewFile(uintptr(pair[0]), "caller")
			defer peer.Close()
			door := os.NewFile(uintptr(pair[1]), "door")
			defer door.Close()
			exe, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, exe, "-test.run=^TestDoor32$")
			cmd.Dir = dir
			cmd.Env = []string{"SHERLOCK_DOOR_TEST=" + mode, "OPENDOORS_LOCAL_DISPLAY=off", "TMPDIR=" + dir}
			cmd.ExtraFiles = []*os.File{door}
			var log bytes.Buffer
			cmd.Stdout = &log
			cmd.Stderr = &log
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			door.Close()
			defer func() {
				cancel()
				if cmd.ProcessState == nil {
					cmd.Wait()
				}
				if t.Failed() {
					t.Log(log.String())
				}
			}()
			send := func(prompt, keys string) {
				t.Helper()
				var got bytes.Buffer
				var buf [4096]byte
				for !bytes.Contains(got.Bytes(), []byte(prompt)) {
					n, err := peer.Read(buf[:])
					if err != nil {
						t.Fatalf("waiting for %q: %v, got %q", prompt, err, got.String()[max(0, got.Len()-200):])
					}
					got.Write(buf[:n])
				}
				if keys != "" {
					if _, err := io.WriteString(peer, keys); err != nil {
						t.Fatal(err)
					}
				}
			}
			send("IBM color", "C")
			send("instructions", "\r\n")
			send("to quit", "1\r")
			for range 3 {
				send("to continue", "\r")
			}
			want := 0
			if mode == "drop" {
				send("What now Sherlock", "")
				peer.Close()
			} else {
				send("What now Sherlock", "goto gallery\r")
				send("What now Sherlock", "goto Baker St.\r")
				for _, answer := range []string{"Walton", "Spring", "Jealousy"} {
					send("        : ", answer+"\r")
				}
				send("for synopsys", "\r")
				send("want a synopsys", "n\r")
				send("to exit", "\r")
				want = 1000
			}
			if err := cmd.Wait(); err != nil {
				t.Fatal(err)
			}
			data := readFile(t, filepath.Join(dir, "sherlock.plr"))
			if len(data) != 174 || data[74] != '1' || player(data).number(ratingField) != want {
				t.Fatalf("record %q", data)
			}
			out := string(readFile(t, filepath.Join(dir, "top.bbs")))
			if !strings.Contains(out, "Fixture Player") || !strings.Contains(out, fmt.Sprintf("%5d\n", want)) {
				t.Fatal(out)
			}
		})
	}
}
