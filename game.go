package main

import (
	"slices"
	"strings"
	"time"

	"sherlock/internal/timing"
)

type game struct {
	screen
	cfg                              config
	schedule                         *timing.Schedule
	name                             string
	local, trackWait                 bool
	editorActive                     bool
	attempts                         int
	started                          time.Time
	caseFile                         mystery
	location, money, passes, minutes int
	strength                         float32
	brokenWatch                      bool
	locked                           [placeCount]bool
	roll                             func() int // one draw in [0,16)
}

func (g *game) start() {
	g.minutes = 60 // 1 PM
	g.money = 25
	g.passes = 2
	g.strength = 1
	for n := 0; n < 4; {
		i := g.roll()
		if i > baker && i < placeCount && i != yard && !g.locked[i] {
			g.locked[i] = true
			n++
		}
	}
}

func (g *game) narrative(a, b, c string) {
	switch r := g.roll(); {
	case r < 5:
		g.write(a)
	case r < 10:
		g.write(b)
	default:
		g.write(c)
	}
}

func destination(name string) int {
	for i, p := range places {
		if slices.Contains(p.aliases, name) {
			return i
		}
	}
	return -1
}

func (g *game) travel(to int, byCab bool) bool {
	switch {
	case to < 0:
		if byCab {
			g.write(badCabAddress)
		} else {
			g.write(badAddress)
		}
		return false
	case to == g.location:
		g.write(alreadyThere)
		return false
	case byCab && g.location != cab:
		g.write(noCab)
		return false
	}
	dist := distances[g.location][to]
	if byCab {
		fare := (dist + 5) / 6
		if fare > g.money {
			g.printf(expensiveCab, g.white, fare, g.light)
			return false
		}
		duration := (dist + 3) / 4
		g.minutes += duration
		g.strength -= float32(float64(duration) * .001)
		g.money -= fare
		g.write(cabRide)
	} else {
		// Keep the original single-precision rounding and integer truncation.
		g.minutes += int(g.strength * float32(dist))
		g.strength += float32(float64(dist) * .002)
	}
	g.location = to
	if to == yard {
		g.passes++
	}
	return true
}

func (g *game) cross() bool {
	if g.location != ferry {
		g.write(noFerry)
		return false
	}
	if g.money < 5 {
		g.write(expensiveFerry)
		return false
	}
	switch r := g.roll(); {
	case r < 8:
		g.write(smooth)
		g.minutes += 20
		g.strength = float32(float64(g.strength) - .1)
	case r < 15:
		g.write(storm)
		g.minutes += 45
	default:
		g.write(needles)
		g.minutes += 30
		g.strength += .5
	}
	g.money -= 5
	g.location = pub
	return true
}

func (g *game) pass() bool {
	if !g.locked[g.location] {
		g.write(notSealed)
		return false
	}
	if g.passes == 0 {
		g.write(noPass)
		return false
	}
	g.write(admit)
	g.locked[g.location] = false
	g.passes--
	g.minutes++
	return true
}

func (g *game) status() {
	g.minutes += 2
	g.write(askTime)
	if g.brokenWatch {
		g.printf(noWatch, g.white, g.money, g.light)
		return
	}
	message := watchTime
	switch r := g.roll(); {
	case r == 15:
		g.brokenWatch = true
		g.printf(smashWatch, g.white, g.money, g.light)
		return
	case r >= 10:
		message = lostWatch
		g.minutes += 2
	}
	g.printf(message, g.white, g.minutes/60, g.minutes%60, g.light, g.white, g.money, g.light)
}

func (g *game) locationHeader() {
	g.write("\r\n\r\n")
	g.box(places[g.location].name)
	g.write("\r\n" + g.light)
}

func (g *game) arrive() {
	g.locationHeader()
	if g.location == baker {
		return
	}
	if g.locked[g.location] {
		g.write(sealed)
		return
	}
	lines := g.caseFile.clues[g.location]
	if lines == nil {
		g.write("        No information here\r\n")
		return
	}
	g.showLines(lines, 2)
}

func (g *game) intro() {
	g.header()
	g.title(g.caseFile)
	g.write("\r\n")
	if g.caseFile.brief == nil {
		g.write(noBrief)
	} else {
		g.showLines(g.caseFile.brief, 7)
	}
	g.pause("to continue", true)
}

func (g *game) investigate() int {
	g.intro()
	g.header()
	g.locationHeader()
	g.narrative(sunny, lunch, rain)
	for g.err == nil {
		g.write(g.white + "\r\n        What now Sherlock? " + g.cyan)
		cmd, arg, _ := strings.Cut(normalize(g.input(true, false)), " ")
		if g.err != nil {
			return 0
		}
		g.write(g.light + "\r\n")
		home := false
		switch cmd {
		case "CAB", "GOTO":
			if g.travel(destination(arg), cmd == "CAB") {
				g.arrive()
				home = g.location == baker
			}
		case "FERRY":
			if g.cross() {
				g.arrive()
			}
		case "PASS":
			if g.pass() {
				g.arrive()
			}
		case "STATUS":
			g.status()
		case "CASE":
			g.intro()
			g.clear()
			g.locationHeader()
			g.minutes += 5
		case "H", "?", "HELP", "DHELP", "MAP":
			switch cmd {
			case "MAP":
				g.minutes += 5
				g.clear()
				g.displayFile("mp", false)
			case "DHELP":
				g.minutes += 2
				g.header()
				g.displayFile("dp", true)
			default:
				g.minutes += 2
				g.header()
				g.displayFile("hp", false)
			}
			if cmd != "MAP" {
				g.write("\r\n")
			}
			g.pause("to return to case", false)
			g.header()
			g.locationHeader()
		case "QUIT", "Q":
			if g.confirm("Sure you want to quit") {
				return 0
			}
		case "PAGE":
			if g.schedule.CanPage(time.Now()) {
				g.err = g.door.PageSysop()
			} else {
				g.write(g.white + "        Sorry, SysOp not available\r\n")
			}
			g.locationHeader()
		case "EDITOR":
			if !g.canEdit() {
				g.write(unknown)
				continue
			}
			if g.editor() {
				g.header()
			}
			g.locationHeader()
		default:
			g.write(unknown)
		}
		if g.minutes >= 11*60 {
			g.write(g.light + messenger)
			g.narrative(solvedByYard, exiled, executed)
			g.write(tooLate)
			g.pause("to exit", false)
			return 0
		}
		if home {
			return g.solve()
		}
	}
	return 0
}

func (g *game) solve() int {
	g.write(returnHome)
	var guesses []string
	for _, q := range g.caseFile.questions {
		g.showLines(q.lines, 0)
		g.write("        : " + g.cyan)
		guesses = append(guesses, g.input(true, false))
		if g.err != nil {
			return 0
		}
		g.write(g.light + "\r\n")
	}
	score := g.caseFile.score(guesses)
	g.write("\r\n")
	if score == 1000 {
		g.write(correct)
	} else {
		g.write(wrong)
	}
	g.write("\r\n")
	g.pause("for synopsys", false)
	return score
}

func (g *game) synopsis() {
	g.header()
	if g.confirm("Do you want a synopsys") {
		g.header()
		g.title(g.caseFile)
		g.write("\r\n")
		if g.caseFile.story == nil {
			g.write("        No synopsys available...\r\n")
		} else {
			g.showLines(g.caseFile.story, 7)
		}
		g.write("\r\n")
		g.pause("for scoring", false)
	}
}
