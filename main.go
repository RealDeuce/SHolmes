// Sherlock Holmes Adventures, based on Michael W. Bayley's original game
// and Stephen Hurd's 3.00 OpenDoors port.
package main

import (
	"errors"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"time"

	od "github.com/RealDeuce/OpenDoors/v6/go/opendoors"
	"sherlock/internal/timing"
)

type config struct{ bbs, doc, bulletin, editor, password string }

var errDenied = errors.New("access denied")

func loadConfig() (config, error) {
	c := config{"BBS", "sherlock.doc", "bullet", "SYSOP", "Mycroft"}
	data, err := os.ReadFile(gameFile("sherlock.cfg"))
	if err != nil {
		return c, err
	}
	lines := dosLines(data)
	for i, field := range []*string{&c.bbs, &c.doc, &c.bulletin, &c.editor, &c.password} {
		if i >= len(lines) {
			return c, fmt.Errorf("can't read configuration file, line %d", i+1)
		}
		limit := 79
		if i == 3 {
			limit = 31
		}
		line, _, _ := strings.Cut(lines[i], "\x00")
		*field = line[:min(len(line), limit)]
	}
	return c, nil
}

func (g *game) report(message string, display bool) {
	f, err := os.OpenFile(gameFile("sherlock.err"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err == nil {
		fmt.Fprintf(f, "%s\n   %s\n%s\n", time.Now().Format(time.ANSIC), g.name, message)
		f.Close()
	}
	if display {
		g.write(g.red + message + "\r\n")
		g.sleep(5)
	}
}

func (g *game) play() error {
	g.start()
	g.graphics()
	g.header()
	if g.confirm("Do you need instructions") {
		g.displayFile("rl", true)
		g.pause("to begin", true)
	}
	if g.err != nil {
		return g.err
	}
	cases, err := catalog()
	if err != nil {
		return err
	}
	if g.choose(cases) {
		score := g.investigate()
		if g.err == nil {
			g.synopsis()
		}
		if g.err != nil {
			// A dropped session forfeits an unfinished case. Preserve an
			// answer already scored if the caller left during the synopsis.
			if !g.local && (errors.Is(g.err, errGameTime) || errors.Is(g.err, od.ErrSessionEnded) || errors.Is(g.err, od.ErrDisconnected)) {
				_, _, err := g.record(score, time.Now())
				if err != nil {
					return err
				}
			}
			return g.err
		}
		if !g.local {
			if err := g.summary(score); err != nil {
				return err
			}
		}
		g.write("\r\n")
		g.pause("to exit", false)
	}
	g.write(g.grey + "\r\n\r\n\r\n")
	if !g.local {
		g.write("Returning to " + g.cfg.bbs + "...\r\n\r\n")
	}
	return g.err
}

func (g *game) run(d *session) error {
	caller, err := d.User()
	if err != nil {
		return err
	}
	term, err := d.Terminal()
	if err != nil {
		return err
	}
	g.rows = term.Rows
	if g.rows < 8 {
		g.rows = 24
	}
	if g.local {
		g.name = "Local Player"
	} else {
		name := caller.NameBytes()
		g.name = strings.TrimRight(string(name[:min(31, len(name))]), " ")
		if g.name == "" {
			return errors.New("missing BBS player name")
		}
	}
	g.write("\x1b[0;37;40m\r\n\r\nThe Adventures of Sherlock Holmes\r\n" +
		"Version 3.00 - 05/22/05\r\nOriginal Programming by: Michael W. Bayley\r\n" +
		"Win32 & *nix port by: Stephen Hurd\r\ndistributed by: BBSFiles.com\r\n\r\n" +
		"ANSI/VT100 emulation required.\r\n\r\n")
	g.cfg, err = loadConfig()
	if err != nil {
		g.report(err.Error(), !os.IsNotExist(err))
	}
	if !g.local {
		data, err := os.ReadFile(gameFile("sherlock.tim"))
		if err == nil {
			g.schedule, err = timing.Decode(data)
		}
		if err != nil && !os.IsNotExist(err) {
			g.schedule = nil
			g.report("Error in time control file.", false)
		}
		g.trackWait = g.schedule.RequiresWait(int(caller.Security))
	}
	usage, err := g.prepare(g.started)
	if err != nil {
		return err
	}
	if g.err != nil {
		return g.err
	}
	if !g.local {
		limit, denied := g.schedule.Limit(g.started, int(caller.Security), usage)
		if denied != "" {
			g.write("        " + denied + "\r\n")
			return errDenied
		}
		if limit > 0 {
			balance, err := d.TimeRemaining()
			if err != nil {
				return err
			}
			if balance.AtMaximum || balance.Duration > limit {
				d.deadline = limit
			}
			if err := d.UpdateSettings(func(s *od.Settings) error {
				s.Options.Paging = od.PageEnabled // The game checks :SYSOP before paging.
				return nil
			}); err != nil {
				return err
			}
		}
	}
	return g.play()
}

func launch(args []string) (od.Config, od.Setup, error) {
	cfg := od.Config{Program: "The Adventures of Sherlock Holmes", Version: "3.00", EncodingErrors: od.Replace}
	var setup od.Setup
	fs := flag.NewFlagSet("sherlock", flag.ContinueOnError)
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "Usage: sherlock [node [path [handle]]] or sherlock [options]")
		fs.PrintDefaults()
	}
	cfg.RegisterFlags(fs)
	if err := fs.Parse(args); err != nil {
		return cfg, setup, err
	}
	var handle uintptr
	if fs.NArg() > 0 {
		node, err := strconv.ParseUint(fs.Arg(0), 10, 16)
		if err != nil || fs.NArg() > 3 || cfg.Local || cfg.DropFile != "" || cfg.Node != 0 {
			return cfg, setup, errors.New("usage: sherlock [node [path [handle]]]")
		}
		cfg.Node = uint16(node)
		cfg.DropFile = fs.Arg(1)
		if fs.NArg() == 3 {
			n, err := strconv.ParseUint(fs.Arg(2), 10, strconv.IntSize)
			if err != nil {
				return cfg, setup, fmt.Errorf("invalid handle: %w", err)
			}
			handle = uintptr(n)
		}
	} else if cfg.Node == 0 && cfg.DropFile == "" {
		cfg.Local = true
	}
	setup.BeforeInit = func(s *od.Settings) error {
		s.Options.Disabled |= od.DisableNamePrompt
		if handle != 0 {
			s.Connection.OpenHandle = handle
			s.Connection.UseSocket = isSocket(handle)
		}
		return nil
	}
	return cfg, setup, cfg.Validate()
}

func run(args []string) error {
	cfg, setup, err := launch(args)
	if err != nil {
		return err
	}
	return cfg.RunWith(setup, func(d *od.Door) error {
		live := &session{Door: d}
		g := game{screen: screen{door: live}, local: cfg.Local, started: time.Now(), roll: func() int { return rand.IntN(16) }}
		err := g.run(live)
		if errors.Is(err, errGameTime) {
			return errDenied
		}
		if err != nil && !errors.Is(err, errDenied) && !errors.Is(err, od.ErrSessionEnded) {
			g.report(err.Error(), true)
		}
		return err
	})
}

func main() {
	err := run(os.Args[1:])
	if err == nil || errors.Is(err, flag.ErrHelp) {
		return
	}
	if !errors.Is(err, errDenied) {
		fmt.Fprintln(os.Stderr, err)
	}
	os.Exit(1)
}
