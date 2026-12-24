package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"sherlock/internal/gamefile"
)

func (g *game) canEdit() bool {
	return g.local || g.editorActive || upper(g.name) == upper(g.cfg.editor)
}

var editFields = []struct {
	label, prompt, invalid string
	max                    int
}{
	{"Player name ", "Enter new name", "Name too long", 31},
	{"Total cases ", "Enter new case count (0-100)", "Bad case count", 100},
	{"Total score ", "Enter new total score (0-100000)", "Bad total score", 100000},
	{"Rating      ", "Enter new rating (0-1000)", "Bad rating value", 1000},
	{"Last date   ", "Enter new date (Mmm DD YYYY)", "Bad date", 11},
	{"Seconds used", "Enter new seconds played (0-86400)", "Bad seconds value", 86400},
	{"Cases played", "Enter new case count (0-100)", "Bad case count", 100},
	{"Game tags   ", "Toggle which case # (1-100)", "Bad case number", 100},
}

func (p *player) edit(i int, value string) error {
	if value == "" {
		return nil
	}
	spec := editFields[i]
	invalid := errors.New(spec.invalid)
	switch i {
	case nameField:
		if len(value) > spec.max {
			return invalid
		}
		return p.set(i, upper(value))
	case dateField:
		if _, err := time.Parse("Jan _2 2006", value); err != nil || len(value) != 11 {
			return invalid
		}
		return p.set(i, value)
	}
	n, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || n < 0 || n > spec.max {
		return invalid
	}
	if i == flagsField {
		if n == 0 {
			return invalid
		}
		index := offsets[flagsField] + n - 1
		if p[index] == '0' {
			p[index] = '1'
		} else {
			p[index] = '0'
		}
		return nil
	}
	return p.setNumber(i, n)
}

func (g *game) displayRecord(p player) {
	g.write("\x1b[9;1H")
	for i, f := range editFields {
		g.printf("\x1b[K        %s[%s%d%s] %s: %s", g.white, g.cyan, i+1, g.white, f.label, g.light)
		if i == flagsField {
			for start := 74; start < len(p); start += 25 {
				if start > 74 {
					g.write("\r\n\x1b[K                          ")
				}
				g.write(string(p[start : start+25]))
			}
		} else {
			val := p.field(i)
			if i != nameField {
				val = fmt.Sprintf("%11s", val)
			}
			g.write(val + "\r\n")
		}
	}
	g.write("\x1b[21;1H" + g.white + "        Item # to change, [P] for previous, [N] for next, [Q] to quit.")
}

func (g *game) editPrompt(prompt string) string {
	g.write("\x1b[22;9H\x1b[K" + g.white + prompt + ": " + g.cyan)
	return g.input(false, false)
}

func (g *game) editorError(msg string) {
	g.write("\x1b[22;9H\x1b[K" + g.red + "Error - " + msg + ".\a")
	g.sleep(4)
}

// Only lock while reading and committing. Refuse a stale edit if another
// node updated or removed the record while the operator was typing.
func (g *game) editRecord(index int, old, p player) (roster, error) {
	var r roster
	err := gamefile.WithPlayers(func() error {
		var err error
		r, err = readPlayers()
		if err != nil || old == p {
			return err
		}
		if index >= len(r) || r[index] != old {
			return errors.New("player record changed on another node")
		}
		r[index] = p
		return r.save()
	})
	if err == nil && old != p && upper(old.name()) == upper(g.name) {
		g.name = p.name()
	}
	return r, err
}

func (g *game) editor() bool {
	if !g.editorActive {
		g.write(g.white + "Enter password: " + g.cyan)
		password := g.input(false, true)
		g.erase(16)
		if g.err != nil {
			return false
		}
		if password != g.cfg.password {
			g.attempts++
			if g.attempts >= 3 {
				g.report("-> Illegal attempt to enter editor!", true)
				g.err = errDenied
			}
			return false
		}
		g.editorActive = true
	}
	g.report("-> Editor entered!", false)
	g.header()
	g.box("Sherlock Editor")
	index := 0
	r, err := g.editRecord(index, player{}, player{})
	if err != nil {
		g.err = err
		return false
	}
	if len(r) == 0 {
		g.write(g.white + "        Player file empty!")
		g.sleep(5)
		return true
	}
	p := r[index]
	for g.err == nil {
		g.displayRecord(p)
		cmd := upper(g.editPrompt("Enter edit command"))
		switch cmd {
		case "P", "N", "Q":
			r, err = g.editRecord(index, r[index], p)
			if err != nil {
				g.err = err
				return false
			}
			if cmd == "Q" {
				return true
			}
			if len(r) == 0 {
				return true
			}
			if cmd == "P" {
				if index == 0 {
					g.editorError("Start of file")
				} else {
					index--
				}
			} else if index+1 >= len(r) {
				g.editorError("End of file")
			} else {
				index++
			}
			index = min(index, len(r)-1)
			p = r[index]
		default:
			if len(cmd) != 1 || cmd[0] < '1' || cmd[0] > '8' {
				continue
			}
			i := int(cmd[0] - '1')
			value := g.editPrompt(editFields[i].prompt)
			if err := p.edit(i, value); err != nil {
				g.editorError(err.Error())
			}
		}
	}
	return false
}
