package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

// Preserve CP437 bytes, including letters that aren't valid UTF-8.
func upper(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'a' && c <= 'z' {
			b[i] = c - 32
		}
	}
	return string(b)
}

func dosLines(data []byte) []string {
	text, _, _ := strings.Cut(string(data), "\x1a")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	if text == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(text, "\n"), "\n")
}

// DOS installations often have uppercase file names. Reuse the original
// spelling for updates so a second player database isn't created on Unix.
func gameFile(name string) string {
	if _, err := os.Stat(name); !os.IsNotExist(err) {
		return name
	}
	entries, _ := os.ReadDir(".")
	for _, e := range entries {
		if strings.EqualFold(name, e.Name()) {
			return e.Name()
		}
	}
	return name
}

// Both guesses and acceptable answers went through seven %s conversions.
func normalize(s string) string {
	words := strings.Fields(s)
	return upper(strings.Join(words[:min(7, len(words))], " "))
}

type question struct {
	lines   []string
	answers []string
}

type mystery struct {
	number, tag  int
	title        string
	brief, story []string
	clues        [placeCount][]string
	questions    []question
}

func parseCase(data []byte) mystery {
	records := make(map[string][]string)
	current := ""
	for _, line := range dosLines(data) {
		token, _, _ := strings.Cut(normalize(line), " ")
		if token == ":ENDC" {
			break
		}
		if token == ":ENDR" {
			current = ""
			continue
		}
		if current != "" {
			records[current] = append(records[current], line)
		} else if strings.HasPrefix(token, ":") {
			current = token
			records[token] = []string{}
		}
	}
	first := func(key string) string {
		if len(records[key]) == 0 {
			return ""
		}
		return records[key][0]
	}
	m := mystery{title: first(":TITLE"), brief: records[":CASE"], story: records[":STORY"]}
	tag, _, _ := strings.Cut(normalize(first(":ID_TAG")), " ")
	m.tag, _ = strconv.Atoi(tag)
	for i, place := range places[1:] {
		m.clues[i+1] = records[":"+place.tag]
	}
	for i := 1; i <= 4; i++ {
		q := question{lines: records[fmt.Sprintf(":QUESTION_%d", i)]}
		if strings.TrimSpace(strings.Join(q.lines, "")) == "" {
			continue
		}
		for _, answer := range records[fmt.Sprintf(":SOLUTION_%d", i)] {
			if a := normalize(answer); a != "" {
				q.answers = append(q.answers, a)
			}
		}
		if len(q.answers) > 0 {
			m.questions = append(m.questions, q)
		}
	}
	return m
}

func catalog() ([]mystery, error) {
	entries, err := os.ReadDir(".")
	if err != nil {
		return nil, err
	}
	var cases []mystery
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(upper(entry.Name()), ".SHL") {
			continue
		}
		data, err := os.ReadFile(entry.Name())
		if err != nil {
			return nil, err
		}
		c := parseCase(data)
		c.number = len(cases) + 1
		cases = append(cases, c)
		if len(cases) == 100 {
			break
		}
	}
	if len(cases) == 0 {
		return nil, fmt.Errorf("no case files")
	}
	return cases, nil
}

func (m mystery) score(guesses []string) int {
	hits := 0
	for i, q := range m.questions {
		if i < len(guesses) && slices.Contains(q.answers, normalize(guesses[i])) {
			hits++
		}
	}
	switch {
	case hits == len(m.questions):
		return 1000
	case hits == 0:
		return 50
	default:
		return 600 / len(m.questions) * hits
	}
}
