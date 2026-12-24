package timing

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"
)

func TestDistribution(t *testing.T) {
	def, err := os.ReadFile("../../times.def")
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("../../sherlock.tim")
	if err != nil {
		t.Fatal(err)
	}
	data, err := Compile(def)
	if err != nil || len(data) != 232 || !bytes.Equal(data, want) {
		t.Errorf("timegen: %v, %d bytes", err, len(data))
	}
	if _, err := Decode(data[:231]); err == nil {
		t.Error("accepted short record")
	}
	s, err := Decode(want)
	if err != nil {
		t.Fatal(err)
	}
	if s.RequiresWait(5) || !s.RequiresWait(7) || s.RequiresWait(8) {
		t.Fatal("wait classes")
	}
	at := func(hour int) time.Time { return time.Date(2026, 1, 1, hour, 0, 0, 0, time.Local) }
	for _, tc := range []struct {
		hour, level int
		usage       Usage
		minutes     int
		message     string
	}{
		{0, 5, Usage{}, 0, "access level"},
		{0, 6, Usage{}, 60, ""},
		{6, 6, Usage{}, 0, "period"},
		{9, 8, Usage{}, 30, ""},
		{10, 8, Usage{}, 120, ""},
		{16, 8, Usage{}, 30, ""},
		{20, 8, Usage{}, 60, ""},
		{23, 7, Usage{Games: 2}, 0, "case limit"},
		{23, 7, Usage{LastEnd: at(23).Add(-29 * time.Minute)}, 0, "waited"},
		{23, 7, Usage{LastEnd: at(23).Add(-30 * time.Minute)}, 45, ""},
	} {
		minutes, msg := s.Limit(at(tc.hour), tc.level, tc.usage)
		if minutes != time.Duration(tc.minutes)*time.Minute || !strings.Contains(msg, tc.message) {
			t.Errorf("%+v: %d %q", tc, minutes, msg)
		}
	}
	s.DailyMinutes[7] = 15
	if n, _ := s.Limit(at(10), 10, Usage{Seconds: 61}); n != 839*time.Second {
		t.Error(n)
	}
	if _, m := s.Limit(at(10), 10, Usage{Seconds: 900}); !strings.Contains(m, "daily time") {
		t.Error(m)
	}
	s.Open, s.Close = 22*3600, 2*3600
	if !s.CanPage(at(23)) || !s.CanPage(at(1)) || s.CanPage(at(12)) {
		t.Error("overnight paging")
	}
}

func TestCompilerErrors(t *testing.T) {
	for _, bad := range []string{":SYSOP 2488 0000", ":DAYG 001", ":DAYT 1 2 3 4 5 6 7 8 9", ":BAD", strings.Repeat(":TIME 0000 1 1 1 1 1 1 1 1\n", 9)} {
		if _, err := Compile([]byte(bad)); err == nil {
			t.Errorf("compiled %q", bad)
		}
	}
}
