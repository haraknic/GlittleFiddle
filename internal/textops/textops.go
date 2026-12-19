package textops

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

type Step struct {
	Operation string `json:"operation"`
	Value     string `json:"value,omitempty"`
	Enabled   bool   `json:"enabled"`
}
type Stat struct {
	Operation string `json:"operation"`
	Before    int    `json:"before"`
	After     int    `json:"after"`
}

func Apply(input, op, value string) (string, error) {
	lines := strings.Split(input, "\n")
	switch op {
	case "trim":
		for i := range lines {
			lines[i] = strings.TrimSpace(lines[i])
		}
	case "lower":
		input = strings.ToLower(input)
		lines = strings.Split(input, "\n")
	case "upper":
		input = strings.ToUpper(input)
		lines = strings.Split(input, "\n")
	case "title":
		for i, l := range lines {
			r := []rune(strings.ToLower(strings.TrimSpace(l)))
			if len(r) > 0 {
				r[0] = unicode.ToUpper(r[0])
			}
			lines[i] = string(r)
		}
	case "dedupe":
		lines = unique(lines)
	case "sort":
		sort.SliceStable(lines, func(i, j int) bool { return naturalLess(lines[i], lines[j]) })
	case "reverse":
		for i, j := 0, len(lines)-1; i < j; i, j = i+1, j-1 {
			lines[i], lines[j] = lines[j], lines[i]
		}
	case "prefix":
		for i := range lines {
			lines[i] = value + lines[i]
		}
	case "suffix":
		for i := range lines {
			lines[i] += value
		}
	case "filter":
		re, err := regexp.Compile(value)
		if err != nil {
			return "", err
		}
		out := lines[:0]
		for _, l := range lines {
			if re.MatchString(l) {
				out = append(out, l)
			}
		}
		lines = out
	case "replace":
		parts := strings.SplitN(value, "=>", 2)
		if len(parts) != 2 {
			return "", fmt.Errorf("enter search text => replacement")
		}
		input = strings.ReplaceAll(input, parts[0], parts[1])
		lines = strings.Split(input, "\n")
	case "mask":
		keep, err := strconv.Atoi(value)
		if err != nil || keep < 0 {
			return "", fmt.Errorf("characters to preserve must be zero or greater")
		}
		for i, l := range lines {
			r := []rune(l)
			n := len(r) - keep
			if n < 0 {
				n = 0
			}
			lines[i] = strings.Repeat("*", n) + string(r[n:])
		}
	case "clean":
		input = strings.Map(func(r rune) rune {
			if r == 0x200b || r == 0xfeff || r == 0x200c || r == 0x200d || (unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t') {
				return -1
			}
			return r
		}, input)
		lines = strings.Split(input, "\n")
	case "unique-sort":
		lines = unique(lines)
		sort.SliceStable(lines, func(i, j int) bool { return naturalLess(lines[i], lines[j]) })
	default:
		return "", fmt.Errorf("unknown operation: %s", op)
	}
	return strings.Join(lines, "\n"), nil
}
func unique(lines []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, s := range lines {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
func naturalLess(a, b string) bool {
	ra, rb := []rune(strings.ToLower(a)), []rune(strings.ToLower(b))
	for i, j := 0, 0; i < len(ra) && j < len(rb); {
		if unicode.IsDigit(ra[i]) && unicode.IsDigit(rb[j]) {
			x, y := i, j
			for x < len(ra) && unicode.IsDigit(ra[x]) {
				x++
			}
			for y < len(rb) && unicode.IsDigit(rb[y]) {
				y++
			}
			na, nb := strings.TrimLeft(string(ra[i:x]), "0"), strings.TrimLeft(string(rb[j:y]), "0")
			if len(na) != len(nb) {
				return len(na) < len(nb)
			}
			if na != nb {
				return na < nb
			}
			if x-i != y-j {
				return x-i < y-j
			}
			i, j = x, y
			continue
		}
		if ra[i] != rb[j] {
			return ra[i] < rb[j]
		}
		i++
		j++
	}
	return len(ra) < len(rb)
}
func RunPipeline(input string, steps []Step) (string, []Stat, error) {
	stats := []Stat{}
	for _, s := range steps {
		if !s.Enabled {
			continue
		}
		before := len(strings.Split(input, "\n"))
		out, err := Apply(input, s.Operation, s.Value)
		if err != nil {
			return input, stats, fmt.Errorf("%s: %w", s.Operation, err)
		}
		input = out
		stats = append(stats, Stat{s.Operation, before, len(strings.Split(input, "\n"))})
	}
	return input, stats, nil
}
