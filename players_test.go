package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

func writeFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestPlayerFiles(t *testing.T) {
	t.Chdir(t.TempDir())
	now := time.Date(2026, 8, 2, 11, 12, 13, 0, time.Local)
	g, _ := scripted("")
	g.name = "Dr. Watson"
	g.cfg.bulletin = "scores.bbs"
	g.started = now.Add(-73 * time.Second)
	g.caseFile.tag = 100
	g.trackWait = true
	p, msg, err := g.record(200, now)
	if err != nil || msg != "" {
		t.Fatal(msg, err)
	}
	want := "Dr. Watson" + strings.Repeat("\x00", 22) + "  1\x00    200\x00  200\x00Aug  2 2026\x00     73\x00  1\x00" + strings.Repeat("0", 99) + "1"
	if got := readFile(t, "sherlock.plr"); string(got) != want || !bytes.Equal(got, p[:]) {
		t.Fatalf("record %q", got)
	}
	last, err := lastEnd("DR. watson", now)
	if err != nil || !last.Equal(now) {
		t.Fatalf("last end %v %v", last, err)
	}
	g.name = "DR. WATSON"
	for _, tag := range []int{100, 0, 101} {
		g.caseFile.tag = tag
		if _, msg, err := g.record(1000, now); err != nil || msg == "" {
			t.Fatal(tag, msg, err)
		}
		if string(readFile(t, "sherlock.plr")) != want {
			t.Fatal("sample or replay changed player file")
		}
	}
	g.caseFile.tag = 2
	g.started = now
	p, _, err = g.record(1000, now.Add(time.Minute))
	if err != nil || p.number(gamesField) != 2 || p.number(totalField) != 1200 || p.number(ratingField) != 600 || p.number(dailyField) != 2 || p.number(secondsField) != 133 || p[75] != '1' || p[173] != '1' {
		t.Fatal(p, err)
	}
	if !strings.Contains(string(readFile(t, "scores.bbs")), "       DR. WATSON                              2             600\n") {
		t.Errorf("bulletin: %s", readFile(t, "scores.bbs"))
	}
	g.caseFile.tag = 3
	g.started = now.AddDate(0, 0, 1)
	p, _, err = g.record(0, g.started.Add(time.Second))
	if err != nil || p.number(dailyField) != 1 || p.number(secondsField) != 1 || p.number(ratingField) != 400 {
		t.Fatal(p, err)
	}
}

func TestLegacyMaintenance(t *testing.T) {
	t.Chdir(t.TempDir())
	now := time.Date(2026, 3, 31, 22, 10, 0, 0, time.Local)
	row := func(day string) []byte {
		return []byte("Watson\x00" + strings.Repeat("?", 25) + "  1\x00      0\x00    0\x00" + day + "\x00-1119851  4\x00" + strings.Repeat("0", 100))
	}
	current := row("Mar 31 2026")
	edge := row("Mar  1 2026")
	writeFile(t, "SHERLOCK.PLR", bytes.Join([][]byte{row("Feb 28 2026"), edge, current}, nil))
	if updated, err := maintain(now); err != nil || !updated {
		t.Fatal(updated, err)
	}
	if !bytes.Equal(readFile(t, "SHERLOCK.PLR"), append(edge, current...)) {
		t.Fatal("purge boundary or padding changed")
	}
	if string(readFile(t, "sherlock.dat")) != "Mar 31 2026\x00" {
		t.Fatal("bad maintenance stamp")
	}
	if updated, err := maintain(now); err != nil || updated {
		t.Fatal(updated, err)
	}
	r, err := readPlayers()
	if err != nil || r[1].name() != "Watson" || r[1].usage(now).Seconds != 0 || r[1].usage(now).Games != 4 {
		t.Fatal(r, err)
	}
	writeFile(t, "SHERLOCK.PLR", current[:170])
	if _, err := maintain(now.AddDate(0, 0, 1)); err == nil {
		t.Fatal("truncated record ignored")
	}
	if !bytes.Equal(readFile(t, "SHERLOCK.PLR"), current[:170]) {
		t.Fatal("truncated file overwritten")
	}
}

func TestBulletinOrder(t *testing.T) {
	var r roster
	for i := range 12 {
		var p player
		p.set(nameField, fmt.Sprintf("Player%02d", i))
		p.setNumber(gamesField, i+1)
		p.setNumber(ratingField, 500)
		r = append(r, p)
	}
	r[0].setNumber(ratingField, 501)
	r[1].setNumber(gamesField, 12)
	lines := strings.Split(string(r.bulletin(time.Now())), "\n")
	if len(lines) != 23 || !strings.Contains(lines[10], "Player00") || !strings.Contains(lines[11], "Player01") || !strings.Contains(lines[12], "Player11") || !strings.Contains(lines[19], "Player04") {
		t.Fatal(lines)
	}
}

func TestEditor(t *testing.T) {
	t.Chdir(t.TempDir())
	writeFile(t, "SHERLOCK.CFG", []byte("London\r\nGUIDE.DOC\r\nTOP.BBS\r\nDoctor\r\nCase Sensitive\r\n\x1a"))
	cfg, err := loadConfig()
	if err != nil || cfg != (config{"London", "GUIDE.DOC", "TOP.BBS", "Doctor", "Case Sensitive"}) {
		t.Fatal(cfg, err)
	}
	var r = make(roster, 2)
	for i, n := range []string{"Doctor", "Holmes"} {
		r[i].set(nameField, n)
		copy(r[i][74:], strings.Repeat("0", 100))
	}
	if err := r.save(); err != nil {
		t.Fatal(err)
	}
	g, s := scripted("case sensitive\rCase Sensitive\r1\rWatson\r2\r3\r3\r1800\r4\r600\r5\rJan 03 2026\r6\r720\r7\r2\r8\r100\r8\r101\rn\r8\r1\rp\rq\r")
	g.cfg = cfg
	g.local = false
	g.name = "doctor"
	if !g.canEdit() || g.editor() || !g.editor() || g.err != nil || g.name != "WATSON" || s.keys != "" || strings.Contains(s.String(), "Case Sensitive") {
		t.Fatal("editor prompt", g.err, s.keys)
	}
	players, err := readPlayers()
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"WATSON", "  3", "   1800", "  600", "Jan 03 2026", "    720", "  2"} {
		if players[0].field(i) != want {
			t.Errorf("field %d: %q", i, players[0].field(i))
		}
	}
	if players[0][173] != '1' || players[1][74] != '1' {
		t.Fatal("case flags")
	}
	if _, err := g.editRecord(0, r[0], r[1]); err == nil {
		t.Error("overwrote concurrent changes")
	}
}

func TestEditorLockout(t *testing.T) {
	t.Chdir(t.TempDir())
	g, _ := scripted("bad\rbad\rbad\r")
	g.cfg.password = "good"
	for range 3 {
		if g.editor() {
			t.Fatal("admitted")
		}
	}
	if g.err != errDenied || !strings.Contains(string(readFile(t, "sherlock.err")), "Illegal attempt") {
		t.Fatal(g.err)
	}
}

func TestConcurrentUpdates(t *testing.T) {
	t.Chdir(t.TempDir())
	now := time.Now()
	var results = make(chan error, 6)
	for _, tag := range []int{1, 2, 3, 3, 3, 4} {
		go func() {
			g := game{name: "Holmes", started: now, caseFile: mystery{tag: tag}}
			_, _, err := g.record(100*tag, now)
			results <- err
		}()
	}
	for range cap(results) {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
	r, err := readPlayers()
	if err != nil || len(r) != 1 || r[0].number(totalField) != 1000 || r[0].number(gamesField) != 4 || string(r[0][74:78]) != "1111" {
		t.Fatal(r, err)
	}
}
