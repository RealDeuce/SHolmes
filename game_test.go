package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	od "github.com/RealDeuce/OpenDoors/v6/go/opendoors"
)

type script struct {
	bytes.Buffer
	keys  string
	pages int
}

func (s *script) WriteEmulated(data []byte, to od.Destination) error {
	if to != od.OutputBoth || bytes.IndexByte(data, 0) >= 0 {
		return od.ErrInvalidParameter
	}
	_, err := s.Write(data)
	return err
}
func (s *script) ReadKeyByte() (byte, error) {
	if len(s.keys) == 0 {
		return 0, io.EOF
	}
	k := s.keys[0]
	s.keys = s.keys[1:]
	return k, nil
}
func (s *script) ClearScreen() error        { return nil }
func (s *script) PageSysop() error          { s.pages++; return nil }
func (s *script) Sleep(time.Duration) error { return nil }

func scripted(keys string) (*game, *script) {
	s := &script{keys: keys}
	n := 0
	return &game{screen: screen{door: s, rows: 24}, local: true, name: "Local Player", started: time.Now(), roll: func() int { n++; return n % 16 }}, s
}

func TestDistributedCases(t *testing.T) {
	cases, err := catalog()
	if err != nil || len(cases) != 21 {
		t.Fatalf("found %d cases: %v", len(cases), err)
	}
	for i, m := range cases {
		want := 3
		switch i + 1 {
		case 3, 10, 16, 17:
			want = 2
		}
		if m.number != i+1 || m.tag != m.number || m.title == "" || len(m.brief) == 0 || len(m.story) == 0 || len(m.questions) != want {
			t.Fatalf("case %d: title %q, tag %d, %d questions", i+1, m.title, m.tag, len(m.questions))
		}
		// Play every case through the menu, brief, a sealed location, a pass,
		// the return home, answers, synopsis and exit.
		pauses := func(lines []string) string { return strings.Repeat("\r", 1+(len(lines)+6)/21) }
		keys := fmt.Sprintf("n\r%d\r", i+1) + pauses(m.brief) + "goto gallery\rpass\rgoto 221b\r"
		for _, q := range m.questions {
			keys += q.answers[len(q.answers)-1] + "\r"
		}
		keys += "\ry\r" + pauses(m.story) + "\r"
		g, s := scripted(keys)
		if err := g.play(); err != nil || s.keys != "" || !strings.Contains(s.String(), "elementary") || !strings.Contains(s.String(), m.story[0]) || g.passes != 1 {
			t.Fatalf("case %d: %v, %q remaining, output ends with %q", m.number, err, s.keys, s.String()[max(0, s.Len()-300):])
		}
	}
}

func TestCaseFormatAndScore(t *testing.T) {
	var data strings.Builder
	data.WriteString(":title\r\nTitle\r\n:endr\r\n:ID_TAG\n100\n:ENDR\n")
	for i := 1; i <= 4; i++ {
		fmt.Fprintf(&data, ":question_%d\nWho?\n:ENDR\n:SOLUTION_%d\nMr. Green\nGreen\n:ENDR\n", i, i)
	}
	data.WriteString(":park\n:ENDR\n:ENDC\n:TITLE\nBAD\n:ENDR\n")
	m := parseCase([]byte(data.String()))
	if m.title != "Title" || m.tag != 100 || len(m.questions) != 4 || m.clues[park] == nil || m.clues[cab] != nil {
		t.Fatal(m)
	}
	for hits, want := range []int{50, 150, 300, 450, 1000} {
		if got := m.score([]string{" Mr.   green ", "green", "GREEN", "mr.\tGREEN"}[:hits]); got != want {
			t.Errorf("hits %d: score %d", hits, got)
		}
	}
	if normalize("one two three four five six seven eight") != "ONE TWO THREE FOUR FIVE SIX SEVEN" {
		t.Error("seven-word limit")
	}
}

func TestNavigation(t *testing.T) {
	g, s := scripted("")
	g.start()
	if g.locked[baker] || !g.locked[gallery] || !g.locked[boutique] || g.locked[yard] || !g.locked[lawyers] || !g.locked[hotel] {
		t.Fatal(g.locked)
	}
	if g.travel(-1, false) || g.travel(-1, true) || g.travel(baker, false) || g.travel(yard, true) || g.cross() || g.pass() {
		t.Error("invalid travel succeeded")
	}
	if !g.travel(cab, false) || g.minutes != 104 || g.strength != 1.088 {
		t.Fatal("wrong walking cost")
	}
	if !g.travel(yard, true) || g.minutes != 130 || g.money != 8 || g.passes != 3 {
		t.Fatal("wrong cab cost or missing pass")
	}
	g.travel(cab, false)
	if g.minutes != 237 || g.travel(ferry, true) || !strings.Contains(s.String(), "21 pounds") {
		t.Fatal("fatigue or cab fare")
	}
	g.passes = 0
	g.location = gallery
	if g.pass() || !g.locked[gallery] {
		t.Fatal("entered without pass")
	}
	g.passes++
	if !g.pass() || g.pass() || g.passes != 0 || g.minutes != 238 {
		t.Fatal("bad pass cost")
	}
	count := 0
	for i, p := range places {
		for _, a := range p.aliases {
			if destination(a) != i {
				t.Errorf("wrong destination for %q", a)
			}
			count++
		}
	}
	if count != 139 || destination("YARD") != -1 || distances[ferry][shipping] != 0 || distances[shipping][ferry] != 10 {
		t.Fatal("location table")
	}
}

func TestFerryAndWatch(t *testing.T) {
	for _, tc := range []struct {
		roll, minutes int
		strength      float32
	}{{7, 20, .9}, {8, 45, 1}, {14, 45, 1}, {15, 30, 1.5}} {
		g, _ := scripted("")
		g.roll = func() int { return tc.roll }
		g.location = ferry
		g.strength = 1
		g.money = 4
		if g.cross() {
			t.Fatal("unpaid ferry")
		}
		g.money++
		if !g.cross() || g.location != pub || g.minutes != tc.minutes || g.strength != tc.strength || g.money != 0 || g.cross() {
			t.Fatal(tc)
		}
	}
	g, s := scripted("")
	for _, n := range []int{9, 10, 15, 1} {
		g.roll = func() int { return n }
		g.status()
	}
	if !g.brokenWatch || g.minutes != 10 || !strings.Contains(s.String(), "million pieces") || !strings.Contains(s.String(), "Well Holmes we have") {
		t.Fatal(s.String())
	}
}

func TestDeadlineAndQuit(t *testing.T) {
	for _, n := range []int{0, 5, 10} {
		g, s := scripted("\rgoto gallery\rgoto baker\r\r")
		g.roll = func() int { return n }
		g.minutes = 632
		g.strength = 1
		if g.investigate() != 0 || g.err != nil || !strings.Contains(s.String(), "messenger") || strings.Contains(s.String(), "Mrs. Hudson\r\n        meets") {
			t.Errorf("deadline roll %d", n)
		}
	}
	g, s := scripted("i\rn\rp\rn\r21\r\rwhat\rpage\rq\rn\rquit\ry\rn\r\r")
	if err := g.play(); err != nil || s.pages != 1 || !strings.Contains(s.String(), "mumbling") || g.caseFile.number != 21 {
		t.Fatalf("quit flow: %v %q", err, s.keys)
	}
}

func TestDisplayModesAndPaging(t *testing.T) {
	for _, mode := range []byte{'n', 'i', 'c'} {
		g, s := scripted(string(mode) + "y\rn\rn\r21\r\rh\r\rdhelp\ra\rmap\r\rcase\r\rq\ry\r\r\r")
		if err := g.play(); err != nil || g.minutes != 74 || s.keys != "" {
			t.Fatalf("mode %c: %v, minutes %d, %q", mode, err, g.minutes, s.keys)
		}
		for _, token := range []string{"Good luck, Mycroft", "List of Commands", "[A]bort", "What now Sherlock?"} {
			if !strings.Contains(s.String(), token) {
				t.Errorf("mode %c: missing %q", mode, token)
			}
		}
		if (mode != 'n') != bytes.Contains(s.Bytes(), []byte{0xc9, 0xcd}) {
			t.Errorf("wrong border for %c", mode)
		}
	}
}

func TestLaunch(t *testing.T) {
	for _, tc := range []struct {
		args  []string
		local bool
		node  uint16
		path  string
	}{
		{nil, true, 0, ""}, {[]string{"2"}, false, 2, ""}, {[]string{"3", "/node"}, false, 3, "/node"},
		{[]string{"5", "door.sys", "9"}, false, 5, "door.sys"}, {[]string{"--drop", "door32.sys", "--node", "1"}, false, 1, "door32.sys"},
	} {
		cfg, _, err := launch(tc.args)
		if err != nil || cfg.Local != tc.local || cfg.Node != tc.node || cfg.DropFile != tc.path {
			t.Errorf("%v: %+v %v", tc.args, cfg, err)
		}
	}
	if _, _, err := launch([]string{"1", ".", "oops"}); err == nil {
		t.Error("accepted bad handle")
	}
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
