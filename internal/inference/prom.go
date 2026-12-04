package inference

import (
	"math"
	"strconv"
	"strings"
)

// sample is one Prometheus exposition value.
type sample struct {
	Name   string
	Labels map[string]string
	Value  float64
}

// Text is a parsed Prometheus text payload indexed by metric name.
type Text struct {
	byName map[string][]sample
}

// Parse reads Prometheus text exposition. Comment lines and NaN/Inf are skipped.
func Parse(raw string) Text {
	t := Text{byName: map[string][]sample{}}
	for _, line := range strings.Split(raw, "\n") {
		sm, ok := parseLine(line)
		if !ok {
			continue
		}
		t.byName[sm.Name] = append(t.byName[sm.Name], sm)
	}
	return t
}

// HasPrefix reports whether any metric name starts with prefix.
func (t Text) HasPrefix(prefix string) bool {
	for name := range t.byName {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

// Sum adds every series of name.
func (t Text) Sum(name string) (float64, bool) {
	series := t.byName[name]
	if len(series) == 0 {
		return 0, false
	}
	var n float64
	for _, s := range series {
		n += s.Value
	}
	return n, true
}

// Max returns the largest series of name.
// Scheduler gauges are often repeated once per tensor-parallel rank with the
// same global value, so the max avoids multiplying a metric by the GPU count.
func (t Text) Max(name string) (float64, bool) {
	series := t.byName[name]
	if len(series) == 0 {
		return 0, false
	}
	m := series[0].Value
	for _, s := range series[1:] {
		if s.Value > m {
			m = s.Value
		}
	}
	return m, true
}

// FirstLabel returns the first non-empty label value on name.
func (t Text) FirstLabel(name, key string) string {
	for _, s := range t.byName[name] {
		if v := s.Labels[key]; v != "" {
			return v
		}
	}
	return ""
}

func parseLine(line string) (sample, bool) {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return sample{}, false
	}
	if !isIdentStart(line[0]) {
		return sample{}, false
	}
	i := 1
	for i < len(line) && isIdent(line[i]) {
		i++
	}
	sm := sample{Name: line[:i]}
	if i < len(line) && line[i] == '{' {
		j, labels, ok := scanLabels(line, i)
		if !ok {
			return sample{}, false
		}
		sm.Labels = labels
		i = j
	}
	for i < len(line) && line[i] == ' ' {
		i++
	}
	if i >= len(line) {
		return sample{}, false
	}
	end := i
	for end < len(line) && line[end] != ' ' {
		end++
	}
	raw := line[i:end]
	switch raw {
	case "NaN", "Inf", "+Inf", "-Inf":
		return sample{}, false
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return sample{}, false
	}
	sm.Value = v
	return sm, true
}

func scanLabels(line string, open int) (int, map[string]string, bool) {
	// open points at '{'.
	j := open + 1
	inQ := false
	esc := false
	for j < len(line) {
		c := line[j]
		if inQ {
			if esc {
				esc = false
			} else if c == '\\' {
				esc = true
			} else if c == '"' {
				inQ = false
			}
		} else if c == '"' {
			inQ = true
		} else if c == '}' {
			return j + 1, parseLabels(line[open+1 : j]), true
		}
		j++
	}
	return 0, nil, false
}

func parseLabels(s string) map[string]string {
	labels := map[string]string{}
	i := 0
	for i < len(s) {
		for i < len(s) && (s[i] == ',' || s[i] == ' ') {
			i++
		}
		if i >= len(s) {
			break
		}
		start := i
		for i < len(s) && s[i] != '=' {
			i++
		}
		key := strings.TrimSpace(s[start:i])
		if i >= len(s) || s[i] != '=' {
			break
		}
		i++
		if i < len(s) && s[i] == '"' {
			i++
			var b strings.Builder
			for i < len(s) {
				if s[i] == '\\' && i+1 < len(s) {
					b.WriteByte(s[i+1])
					i += 2
					continue
				}
				if s[i] == '"' {
					i++
					break
				}
				b.WriteByte(s[i])
				i++
			}
			if key != "" {
				labels[key] = b.String()
			}
			continue
		}
		start = i
		for i < len(s) && s[i] != ',' {
			i++
		}
		if key != "" {
			labels[key] = strings.TrimSpace(s[start:i])
		}
	}
	return labels
}

func isIdentStart(b byte) bool {
	return b == '_' || b == ':' || (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func isIdent(b byte) bool {
	return isIdentStart(b) || (b >= '0' && b <= '9')
}
