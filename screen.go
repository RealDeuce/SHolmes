package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	od "github.com/RealDeuce/OpenDoors/v6/go/opendoors"
)

type terminal interface {
	WriteEmulated([]byte, od.Destination) error
	ReadKeyByte() (byte, error)
	ClearScreen() error
	PageSysop() error
	Sleep(time.Duration) error
}

// All display strings are CP437. Keep the first I/O failure so a hangup
// stops further reads and writes, even in the middle of a paged display.
type screen struct {
	door                          terminal
	err                           error
	rows                          int
	mode                          byte
	white, cyan, light, grey, red string
}

func (s *screen) write(text string) {
	if s.err == nil && text != "" {
		s.err = s.door.WriteEmulated([]byte(text), od.OutputBoth)
	}
}
func (s *screen) printf(format string, args ...any) { s.write(fmt.Sprintf(format, args...)) }
func (s *screen) clear() {
	if s.err == nil {
		s.err = s.door.ClearScreen()
	}
}
func (s *screen) sleep(seconds int) {
	if s.err == nil {
		s.err = s.door.Sleep(time.Duration(seconds) * time.Second)
	}
}
func (s *screen) key() byte {
	if s.err != nil {
		return 0
	}
	var k byte
	k, s.err = s.door.ReadKeyByte()
	return k
}
func (s *screen) erase(n int) { s.write(strings.Repeat("\b \b", n)) }

func (s *screen) input(newline, secret bool) string {
	var buf []byte
	for s.err == nil {
		k := s.key()
		switch k {
		case '\r', '\n':
			if newline {
				s.write("\r\n")
			}
			return string(buf)
		case '\b', 127:
			if len(buf) > 0 {
				buf = buf[:len(buf)-1]
				if !secret {
					s.erase(1)
				}
			}
		default:
			if k >= 32 && len(buf) < 80 {
				buf = append(buf, k)
				if !secret {
					s.write(string([]byte{k}))
				}
			}
		}
	}
	return ""
}

func (s *screen) graphics() {
	for s.err == nil {
		s.write("Enter your graphics mode bloke (N=none, I=IBM graphics, [C]=IBM color): ")
		key := s.key()
		s.write("\r\n")
		switch key {
		case 'n', 'N', 'i', 'I':
			s.mode = 'n'
			if key == 'i' || key == 'I' {
				s.mode = 'a'
			}
			s.white, s.light = "\x1b[1m", "\x1b[1m"
			s.cyan, s.grey, s.red = "\x1b[0m", "\x1b[0m", "\x1b[1m"
			return
		case 'c', 'C', '\r', '\n', 0:
			s.mode = 'g'
			s.white, s.cyan, s.light, s.grey, s.red = "\x1b[1;37m", "\x1b[0;36m", "\x1b[1;36m", "\x1b[0;37m", "\x1b[0;31m"
			return
		default:
			s.write("Error - Bad response\r\n\r\n")
			s.sleep(2)
		}
	}
}

func (s *screen) header() {
	s.clear()
	title := s.cyan + "S H E R L O C K   H O L M E S" + s.white
	if s.mode == 'n' {
		rule := strings.Repeat("=", 79)
		s.write(s.white + rule + "\r\n                         " + title + "\r\n" + rule)
	} else {
		rule := strings.Repeat("\xcd", 77)
		s.write(s.white + "\xc9" + rule + "\xbb\r\n\xba                        " + title + "                        \xba\r\n\xc8" + rule + "\xbc")
	}
	s.write("\r\n" + s.light + "\r\n")
}

func (s *screen) box(label string) {
	top, side, bottom, ink := "\xc9", "\xba", "\xc8", s.cyan
	rule := strings.Repeat("\xcd", len(label)+6)
	top += rule + "\xbb"
	bottom += rule + "\xbc"
	if s.mode == 'n' {
		top = strings.Repeat("*", len(label)+8)
		bottom = top
		side = "*"
		ink = s.grey
	}
	s.printf("%s        %s\r\n        %s   %s%s%s   %s\r\n        %s%s\r\n", s.white, top, side, ink, label, s.white, side, bottom, ink)
}

func (s *screen) title(m mystery) {
	s.printf("  %s[%s%3d%s] - %s\r\n", s.light, s.white, m.number, s.light, m.title)
}

func (s *screen) confirm(prompt string) bool {
	s.printf("        %s%s (%sY%s/%s[N]%s)? %s", s.white, prompt, s.cyan, s.white, s.cyan, s.white, s.cyan)
	word, _, _ := strings.Cut(normalize(s.input(true, false)), " ")
	s.write(s.light)
	return word == "Y"
}

func (s *screen) pause(action string, erase bool) {
	prompt := "Press [ENTER] " + action + "..."
	pad := (80 - len(prompt)) / 2
	s.printf("%*s%sPress [%sENTER%s] %s...%s", pad, "", s.white, s.cyan, s.white, action, s.cyan)
	answer := s.input(!erase, false)
	if erase {
		s.erase(pad + len(prompt) + len(answer))
	}
	s.write(s.light)
}

func (s *screen) showLines(lines []string, line int) {
	s.write(s.light)
	for _, text := range lines {
		if s.err != nil {
			return
		}
		s.write(text + "\r\n")
		line++
		if line > 21 {
			s.pause("to continue", true)
			line = 1
		}
	}
}

func (g *game) displayFile(kind string, meter bool) {
	path := gameFile("sherlock." + kind + string(g.mode))
	data, err := os.ReadFile(path)
	if err != nil {
		g.report(err.Error(), true)
		return
	}
	line := 4
	for _, text := range dosLines(data) {
		if g.err != nil {
			return
		}
		if meter && (line >= g.rows-2 || strings.Contains(text, "\f")) {
			const prompt = "Continue? [A]bort, or [N]on-stop or any other key to continue."
			g.write(prompt)
			k := g.key()
			g.erase(len(prompt))
			switch k {
			case 'a', 'A':
				return
			case 'n', 'N':
				meter = false
			}
			line = 0
		} else {
			line++
		}
		g.write(text + "\r\n")
	}
}

func (g *game) choose(cases []mystery) bool {
	page := 0
	redraw := true
	for g.err == nil {
		end := min(page+16, len(cases))
		if redraw {
			g.header()
			for _, m := range cases[page:end] {
				g.title(m)
			}
			g.write(strings.Repeat("\r\n", 18-(end-page)))
			redraw = false
		}
		prompt := "             Enter the case # you wish to play, or [Q] to quit: "
		switch {
		case page > 0 && end < len(cases):
			prompt = " Enter case # you to play, [P] for previous, [N] for next, or [Q] to quit: "
		case page > 0:
			prompt = " Enter the case # you wish to play, [P] for previous page, or [Q] to quit: "
		case end < len(cases):
			prompt = "   Enter the case # you wish to play, [N] for next page, or [Q] to quit: "
		}
		highlight := strings.NewReplacer("#", g.light+"#"+g.white, "[", "["+g.light, "]", g.white+"]")
		g.write(g.white + highlight.Replace(prompt) + g.cyan)
		answer := g.input(false, false)
		g.erase(len(prompt) + len(answer))
		switch upper(answer) {
		case "N":
			if end < len(cases) {
				page += 16
				redraw = true
			}
		case "P":
			if page > 0 {
				page -= 16
				redraw = true
			}
		case "Q":
			return false
		case "EDITOR":
			if g.canEdit() {
				redraw = g.editor()
			}
		default:
			n, err := strconv.Atoi(strings.TrimSpace(answer))
			if err == nil && n > 0 && n <= len(cases) {
				g.caseFile = cases[n-1]
				return true
			}
		}
	}
	return false
}
