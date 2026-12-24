package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"sherlock/internal/gamefile"
	"sherlock/internal/timing"
)

// Keep the original record image. Some old files have nonzero padding
// after the name and even an unterminated (overflowed) seconds field.
type player [174]byte

const (
	nameField = iota
	gamesField
	totalField
	ratingField
	dateField
	secondsField
	dailyField
	flagsField
)

var offsets = [...]int{0, 32, 36, 44, 50, 62, 70, 74}

func (p player) field(i int) string {
	raw := p[offsets[i]:offsets[i+1]]
	if n := bytes.IndexByte(raw, 0); n >= 0 {
		raw = raw[:n]
	}
	return string(raw)
}
func (p player) number(i int) int {
	n, _ := strconv.Atoi(strings.TrimSpace(p.field(i)))
	return n
}
func (p *player) set(i int, s string) error {
	field := p[offsets[i]:offsets[i+1]]
	if len(s) >= len(field) || strings.ContainsRune(s, 0) {
		return fmt.Errorf("player field %d exceeds its fixed width", i+1)
	}
	clear(field)
	copy(field, s)
	return nil
}
func (p *player) setNumber(i, n int) error {
	return p.set(i, fmt.Sprintf("%*d", offsets[i+1]-offsets[i]-1, n))
}
func (p player) name() string { return strings.TrimRight(p.field(nameField), " ") }
func (p player) date() time.Time {
	d, _ := time.Parse("Jan _2 2006", p.field(dateField))
	return d
}
func (p player) usage(now time.Time) timing.Usage {
	if p.date().Format(time.DateOnly) != now.Format(time.DateOnly) {
		return timing.Usage{}
	}
	return timing.Usage{Games: p.number(dailyField), Seconds: max(0, p.number(secondsField))}
}

type roster []player

func (r roster) find(name string) int {
	key := upper(name)
	for i := range r {
		if upper(r[i].name()) == key {
			return i
		}
	}
	return -1
}
func readPlayers() (roster, error) {
	data, err := os.ReadFile(gameFile("sherlock.plr"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	size := len(player{})
	if len(data)%size != 0 {
		return nil, errors.New("incomplete SHERLOCK.PLR record")
	}
	players := make(roster, len(data)/size)
	for i := range players {
		copy(players[i][:], data[i*size:])
	}
	return players, nil
}

func (r roster) save() error {
	data := make([]byte, 0, len(r)*len(player{}))
	for i := range r {
		data = append(data, r[i][:]...)
	}
	return gamefile.Replace(gameFile("sherlock.plr"), data, 0600)
}

func (r roster) bulletin(now time.Time) []byte {
	ranked := slices.Clone(r)
	slices.SortStableFunc(ranked, func(a, b player) int {
		if diff := b.number(ratingField) - a.number(ratingField); diff != 0 {
			return diff
		}
		return b.number(gamesField) - a.number(gamesField)
	})
	const rule = "     -----------------------------------------------------------------\n"
	var out bytes.Buffer
	out.WriteString("\n\n     T H E   A D V E N T U R E S   O F   S H E R L O C K   H O L M E S\n")
	out.WriteString("                  T O P   1 0   R A T E D   S L E U T H S\n\n\n")
	fmt.Fprintf(&out, "                  Last updated: %s\n\n", now.Format(time.ANSIC))
	out.WriteString("            Detective                    Cases Played      Rating     \n" + rule)
	for _, p := range ranked[:min(len(ranked), 10)] {
		name := p.name()
		fmt.Fprintf(&out, "       %s%s     %s           %s\n", name, strings.Repeat(" ", 33-len(name)), p.field(gamesField), p.field(ratingField))
	}
	out.WriteString(rule + "\n")
	return out.Bytes()
}

// The original PLR has no last-finish timestamp. Keep WAIT information
// separately, keyed by the same 31-byte name, only for the current day.
const waitPath = "sherlock.wait"

func lastEnd(name string, now time.Time) (time.Time, error) {
	data, err := os.ReadFile(waitPath)
	if errors.Is(err, os.ErrNotExist) {
		return time.Time{}, nil
	}
	if err != nil {
		return time.Time{}, err
	}
	var last time.Time
	for len(data) >= 40 {
		if string(bytes.TrimRight(data[:32], "\x00")) == upper(name) {
			last = time.Unix(int64(binary.LittleEndian.Uint64(data[32:])), 0).In(now.Location())
		}
		data = data[40:]
	}
	if len(data) != 0 {
		return time.Time{}, errors.New("incomplete SHERLOCK.WAIT record")
	}
	if last.Format(time.DateOnly) != now.Format(time.DateOnly) {
		return time.Time{}, nil
	}
	return last, nil
}
func noteEnd(name string, now time.Time) error {
	var row [40]byte
	copy(row[:32], upper(name))
	binary.LittleEndian.PutUint64(row[32:], uint64(now.Unix()))
	f, err := os.OpenFile(waitPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(row[:])
	return errors.Join(err, f.Close())
}

func maintain(now time.Time) (bool, error) {
	path := gameFile("sherlock.dat")
	stamp := []byte(now.Format("Jan 02 2006") + "\x00")
	prev, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	if bytes.Equal(prev, stamp) {
		return false, nil
	}
	r, err := readPlayers()
	if err != nil {
		return false, err
	}
	// Compare civil dates so a change to daylight saving time costs no day.
	cutoff, _ := time.Parse(time.DateOnly, now.AddDate(0, 0, -30).Format(time.DateOnly))
	kept := slices.DeleteFunc(r, func(p player) bool { d := p.date(); return !d.IsZero() && d.Before(cutoff) })
	if len(kept) != len(r) {
		if err := kept.save(); err != nil {
			return false, err
		}
	}
	if err := os.Remove(waitPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	return true, gamefile.Replace(path, stamp, 0600)
}

func (g *game) prepare(now time.Time) (timing.Usage, error) {
	var usage timing.Usage
	var updated bool
	err := gamefile.WithPlayers(func() error {
		var err error
		updated, err = maintain(now)
		if err != nil || g.local {
			return err
		}
		r, err := readPlayers()
		if err != nil {
			return err
		}
		if i := r.find(g.name); i >= 0 {
			usage = r[i].usage(now)
			if g.trackWait {
				usage.LastEnd, err = lastEnd(g.name, now)
			}
		}
		return err
	})
	if updated {
		g.write("Updating player records, please stand by...")
	}
	g.sleep(3)
	if updated {
		g.erase(43)
	}
	return usage, err
}

func (p *player) credit(name string, tag, score int, started, now time.Time) error {
	u := p.usage(now)
	games := p.number(gamesField) + 1
	if games <= 0 {
		return errors.New("invalid game count in SHERLOCK.PLR")
	}
	total := p.number(totalField) + score
	if err := p.set(nameField, name); err != nil {
		return err
	}
	if err := p.set(dateField, now.Format("Jan _2 2006")); err != nil {
		return err
	}
	seconds := u.Seconds + max(0, int(now.Sub(started)/time.Second))
	for field, value := range map[int]int{
		gamesField: games, totalField: total, ratingField: total / games,
		secondsField: seconds, dailyField: u.Games + 1,
	} {
		if err := p.setNumber(field, value); err != nil {
			return err
		}
	}
	p[offsets[flagsField]+tag-1] = '1'
	return nil
}

func (g *game) record(score int, now time.Time) (player, string, error) {
	tag := g.caseFile.tag
	if tag < 1 || tag > 100 {
		return player{}, "This is a sample case it will not affect your rating.", nil
	}
	var result player
	var message string
	// Reload under the lock. Another node may have scored or edited the
	// same player since the case began.
	err := gamefile.WithPlayers(func() error {
		if g.started.Format(time.DateOnly) != now.Format(time.DateOnly) {
			if _, err := maintain(now); err != nil {
				return err
			}
		}
		r, err := readPlayers()
		if err != nil {
			return err
		}
		i := r.find(g.name)
		if i < 0 {
			i = len(r)
			r = append(r, player{})
			copy(r[i][offsets[flagsField]:], strings.Repeat("0", 100))
		}
		if r[i][offsets[flagsField]+tag-1] != '0' {
			message = "You have already played this case, your rating will not be affected."
			return nil
		}
		if err := r[i].credit(g.name, tag, score, g.started, now); err != nil {
			return err
		}
		if err := r.save(); err != nil {
			return err
		}
		result = r[i]
		if g.trackWait {
			if err := noteEnd(g.name, now); err != nil {
				return err
			}
		}
		if g.cfg.bulletin != "" {
			return gamefile.Replace(g.cfg.bulletin, r.bulletin(now), 0644)
		}
		return nil
	})
	return result, message, err
}

func (g *game) summary(score int) error {
	p, msg, err := g.record(score, time.Now())
	if err != nil {
		return err
	}
	g.header()
	g.write(g.white + "                              SCORING SUMMARY\r\n\r\n" + g.light)
	first, _, _ := strings.Cut(g.name, " ")
	g.printf("        %s you scored %s%d%s points out of a possible %s1000%s.\r\n", first, g.white, score, g.light, g.white, g.light)
	if msg != "" {
		g.write("        " + msg + "\r\n")
	} else {
		g.printf("        You have now played %s%d%s cases.\r\n", g.white, p.number(gamesField), g.light)
		g.printf("        Your current rating is %s%d%s.\r\n", g.white, p.number(ratingField), g.light)
	}
	return g.err
}
