// Package timing implements the Mycroft TIMES.DEF and SHERLOCK.TIM formats.
package timing

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Levels [8]int16
type Period struct {
	Start   int32 // seconds after local midnight
	Minutes Levels
}
type Schedule struct {
	Open, Close                           int32
	Level, DailyMinutes, DailyGames, Wait Levels
	Periods                               [8]Period
}

func Decode(data []byte) (*Schedule, error) {
	var s Schedule
	err := binary.Read(bytes.NewReader(data), binary.LittleEndian, &s)
	return &s, err
}

func seconds(hhmm int16) (int32, error) {
	if hhmm < 0 || hhmm > 2400 || hhmm%100 >= 60 {
		return 0, fmt.Errorf("invalid HHMM value %04d", hhmm)
	}
	return int32(hhmm/100)*3600 + int32(hhmm%100)*60, nil
}

func Compile(data []byte) ([]byte, error) {
	s := Schedule{Open: 8 * 3600, Close: 20 * 3600}
	for i := range s.Level {
		s.Level[i] = int16(i)
		s.DailyMinutes[i] = 60
		s.Wait[i] = 30
		for j := range s.Periods {
			s.Periods[j].Minutes[i] = 30
		}
	}
	arrays := map[string]*Levels{":LEVEL": &s.Level, ":DAYG": &s.DailyGames, ":DAYT": &s.DailyMinutes, ":WAIT": &s.Wait}
	period := 0
	source, _, _ := strings.Cut(string(data), "\x1a")
	for i, line := range strings.Split(source, "\n") {
		line, _, _ = strings.Cut(line, ";")
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		tag := strings.ToUpper(fields[0])
		count := 8
		switch tag {
		case ":SYSOP":
			count = 2
		case ":TIME":
			count = 9
		default:
			if arrays[tag] == nil {
				return nil, fmt.Errorf("line %d: unknown control %s", i+1, tag)
			}
		}
		if len(fields) != count+1 {
			return nil, fmt.Errorf("line %d: %s requires %d values", i+1, tag, count)
		}
		var values [9]int16
		for j, field := range fields[1:] {
			v, err := strconv.ParseInt(field, 10, 16)
			if err != nil || v < 0 {
				return nil, fmt.Errorf("line %d: invalid value %q", i+1, field)
			}
			values[j] = int16(v)
		}
		switch tag {
		case ":SYSOP":
			var err error
			s.Open, err = seconds(values[0])
			if err != nil {
				return nil, err
			}
			s.Close, err = seconds(values[1])
			if err != nil {
				return nil, err
			}
		case ":TIME":
			if period >= len(s.Periods) {
				return nil, fmt.Errorf("line %d: too many periods", i+1)
			}
			start, err := seconds(values[0])
			if err != nil {
				return nil, err
			}
			if period > 0 && start <= s.Periods[period-1].Start {
				return nil, fmt.Errorf("line %d: periods must be in ascending order", i+1)
			}
			s.Periods[period] = Period{start, Levels(values[1:])}
			period++
		default:
			*arrays[tag] = Levels(values[:8])
		}
	}
	return binary.Append(nil, binary.LittleEndian, s)
}

func clock(t time.Time) int32 { return int32(t.Hour()*3600 + t.Minute()*60 + t.Second()) }

func (s *Schedule) CanPage(now time.Time) bool {
	if s == nil {
		return true
	}
	t := clock(now)
	if s.Open > s.Close {
		return t >= s.Open || t <= s.Close
	}
	return t >= s.Open && t <= s.Close
}

type Usage struct {
	Games, Seconds int
	LastEnd        time.Time
}

func (s *Schedule) level(security int) int {
	level := -1
	for i, v := range s.Level {
		if security < int(v) {
			break
		}
		level = i
	}
	return level
}

func (s *Schedule) RequiresWait(security int) bool {
	if s == nil {
		return false
	}
	i := s.level(security)
	return i >= 0 && s.Wait[i] > 0
}

// Limit returns the remaining play time and an optional refusal message.
// A missing .TIM leaves the caller's BBS time balance unchanged.
func (s *Schedule) Limit(now time.Time, security int, u Usage) (time.Duration, string) {
	if s == nil {
		return 0, ""
	}
	level := s.level(security)
	if level < 0 {
		return 0, "You do not have the access level to play this game."
	}
	period := s.Periods[0]
	for _, p := range s.Periods[1:] {
		if p.Start == 0 || clock(now) < p.Start {
			break
		}
		period = p
	}
	limit := time.Duration(period.Minutes[level]) * time.Minute
	if limit <= 0 {
		return 0, "You do not have the access level to play during this time period.\r\n        Try again later."
	}
	if wait := s.Wait[level]; wait > 0 && now.Before(u.LastEnd.Add(time.Duration(wait)*time.Minute)) {
		return 0, "You have not waited sufficient time between cases.\r\n        Try again later."
	}
	if games := s.DailyGames[level]; games > 0 && u.Games >= int(games) {
		return 0, "You have exceeded your daily case limit.\r\n        Try again tomorrow."
	}
	if minutes := int(s.DailyMinutes[level]); minutes > 0 {
		if u.Seconds >= minutes*60 {
			return 0, "You have exceeded your daily time limit.\r\n        Try again tomorrow."
		}
		limit = min(limit, time.Duration(minutes*60-u.Seconds)*time.Second)
	}
	return limit, ""
}
