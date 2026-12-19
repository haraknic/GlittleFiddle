package textops

import (
	"fmt"
	"golang.org/x/text/unicode/norm"
	"math/rand"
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
	case "fuzzy-filter":
		parts := strings.SplitN(value, "|", 2)
		if len(parts) != 2 {
			return "", fmt.Errorf("enter similarity|search text, for example 0.75|hello")
		}
		threshold, err := strconv.ParseFloat(parts[0], 64)
		if err != nil || threshold < 0 || threshold > 1 {
			return "", fmt.Errorf("similarity must be between 0 and 1")
		}
		out := lines[:0]
		for _, line := range lines {
			if fuzzySimilarity(line, parts[1]) >= threshold {
				out = append(out, line)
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
	case "inspect":
		lines = inspect(input)
	case "normalize":
		input = norm.NFC.String(input)
		lines = strings.Split(input, "\n")
	case "remove-accents":
		input = norm.NFC.String(strings.Map(func(r rune) rune {
			if unicode.Is(unicode.Mn, r) {
				return -1
			}
			return r
		}, norm.NFD.String(input)))
		lines = strings.Split(input, "\n")
	case "unique-sort":
		lines = unique(lines)
		sort.SliceStable(lines, func(i, j int) bool { return naturalLess(lines[i], lines[j]) })
	case "pad":
		p, err := sizeAndFill(value, " ")
		if err != nil {
			return "", err
		}
		for i, line := range lines {
			n := p.size - len([]rune(line))
			if n > 0 {
				lines[i] = line + strings.Repeat(p.fill, n)
			}
		}
	case "truncate":
		p, err := sizeAndFill(value, "")
		if err != nil {
			return "", err
		}
		for i, line := range lines {
			r := []rune(line)
			if len(r) > p.size {
				lines[i] = string(r[:p.size]) + p.fill
			}
		}
	case "columns":
		var err error
		lines, err = extractColumns(lines, value)
		if err != nil {
			return "", err
		}
	case "template":
		for i, line := range lines {
			lines[i] = strings.NewReplacer("{line}", line, "{n}", strconv.Itoa(i+1)).Replace(value)
		}
	case "escape":
		input = strings.NewReplacer("\\", "\\\\", "\r", "\\r", "\n", "\\n", "\t", "\\t", "\"", "\\\"").Replace(input)
		lines = []string{input}
	case "unescape":
		input = strings.NewReplacer("\\n", "\n", "\\r", "\r", "\\t", "\t", "\\\"", "\"", "\\\\", "\\").Replace(input)
		lines = strings.Split(input, "\n")
	case "transpose":
		var err error
		lines, err = transpose(lines, value)
		if err != nil {
			return "", err
		}
	case "line-chunks":
		n, err := strconv.Atoi(value)
		if err != nil || n < 1 {
			return "", fmt.Errorf("chunk size must be a positive number")
		}
		chunks := []string{}
		for i := 0; i < len(lines); i += n {
			end := i + n
			if end > len(lines) {
				end = len(lines)
			}
			chunks = append(chunks, strings.Join(lines[i:end], "\n"))
		}
		lines = []string{strings.Join(chunks, "\n\n")}
	case "sample":
		var err error
		lines, err = sample(lines, value)
		if err != nil {
			return "", err
		}
	case "frequency":
		lines = frequency(input, value)
	case "set-common", "set-left", "set-right":
		lines = setLines(lines, strings.Split(value, "\n"), op)
	case "compare":
		lines = compareLines(lines, strings.Split(value, "\n"))
	default:
		return "", fmt.Errorf("unknown operation: %s", op)
	}
	return strings.Join(lines, "\n"), nil
}

type sizeFill struct {
	size int
	fill string
}

func sizeAndFill(value, fallback string) (sizeFill, error) {
	parts := strings.SplitN(value, "|", 2)
	n, err := strconv.Atoi(parts[0])
	if err != nil || n < 0 {
		return sizeFill{}, fmt.Errorf("length must be zero or greater")
	}
	fill := fallback
	if len(parts) > 1 {
		fill = parts[1]
	}
	if fill == "" {
		fill = " "
	}
	if len([]rune(fill)) != 1 {
		return sizeFill{}, fmt.Errorf("fill must be a single character")
	}
	return sizeFill{n, fill}, nil
}
func extractColumns(lines []string, value string) ([]string, error) {
	parts := strings.SplitN(value, "|", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("use delimiter|column numbers (for example ,|0,2)")
	}
	delimiter := parts[0]
	if delimiter == "\\t" {
		delimiter = "\t"
	}
	indexes := strings.Split(parts[1], ",")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		fields := strings.Split(line, delimiter)
		selected := []string{}
		for _, s := range indexes {
			n, err := strconv.Atoi(strings.TrimSpace(s))
			if err != nil || n < 0 {
				return nil, fmt.Errorf("column numbers start at 0")
			}
			if n < len(fields) {
				selected = append(selected, fields[n])
			}
		}
		out = append(out, strings.Join(selected, delimiter))
	}
	return out, nil
}
func transpose(lines []string, delimiter string) ([]string, error) {
	if delimiter == "" {
		delimiter = "\\t"
	}
	if delimiter == "\\t" {
		delimiter = "\t"
	}
	rows := make([][]string, len(lines))
	width := 0
	for i, l := range lines {
		rows[i] = strings.Split(l, delimiter)
		if len(rows[i]) > width {
			width = len(rows[i])
		}
	}
	out := make([]string, width)
	for col := 0; col < width; col++ {
		cells := make([]string, len(rows))
		for row := range rows {
			if col < len(rows[row]) {
				cells[row] = rows[row][col]
			}
		}
		out[col] = strings.Join(cells, delimiter)
	}
	return out, nil
}
func sample(lines []string, value string) ([]string, error) {
	parts := strings.SplitN(value, "|", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("choose first|N, last|N, every|N, or random|N")
	}
	n, err := strconv.Atoi(parts[1])
	if err != nil || n < 1 {
		return nil, fmt.Errorf("sample size must be a positive number")
	}
	switch parts[0] {
	case "first":
		if n < len(lines) {
			return lines[:n], nil
		}
	case "last":
		if n < len(lines) {
			return lines[len(lines)-n:], nil
		}
	case "every":
		out := []string{}
		for i := n - 1; i < len(lines); i += n {
			out = append(out, lines[i])
		}
		return out, nil
	case "random":
		if n >= len(lines) {
			return lines, nil
		}
		indexes := rand.Perm(len(lines))[:n]
		sort.Ints(indexes)
		out := make([]string, n)
		for i, j := range indexes {
			out[i] = lines[j]
		}
		return out, nil
	default:
		return nil, fmt.Errorf("unknown sampling mode %q", parts[0])
	}
	return lines, nil
}
func frequency(input, value string) []string {
	parts := strings.SplitN(value, "|", 2)
	mode := "words"
	limit := 10
	if len(parts) > 0 && parts[0] != "" {
		mode = parts[0]
	}
	if len(parts) > 1 {
		if n, e := strconv.Atoi(parts[1]); e == nil && n > 0 {
			limit = n
		}
	}
	counts := map[string]int{}
	switch mode {
	case "lines":
		for _, s := range strings.Split(input, "\n") {
			counts[s]++
		}
	case "characters":
		for _, r := range input {
			counts[string(r)]++
		}
	default:
		for _, s := range strings.FieldsFunc(strings.ToLower(input), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) && r != '\'' }) {
			counts[s]++
		}
	}
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if counts[keys[i]] == counts[keys[j]] {
			return keys[i] < keys[j]
		}
		return counts[keys[i]] > counts[keys[j]]
	})
	if len(keys) > limit {
		keys = keys[:limit]
	}
	out := make([]string, len(keys))
	for i, k := range keys {
		out[i] = fmt.Sprintf("%d\t%s", counts[k], k)
	}
	return out
}
func setLines(left, right []string, op string) []string {
	lset, rset := map[string]bool{}, map[string]bool{}
	for _, s := range left {
		lset[s] = true
	}
	for _, s := range right {
		rset[s] = true
	}
	out := []string{}
	switch op {
	case "set-common":
		for _, s := range left {
			if rset[s] {
				out = append(out, s)
			}
		}
	case "set-left":
		for _, s := range left {
			if !rset[s] {
				out = append(out, s)
			}
		}
	case "set-right":
		for _, s := range right {
			if !lset[s] {
				out = append(out, s)
			}
		}
	}
	return unique(out)
}
func compareLines(left, right []string) []string {
	out := []string{}
	n := len(left)
	if len(right) > n {
		n = len(right)
	}
	for i := 0; i < n; i++ {
		if i >= len(left) {
			out = append(out, "+ "+right[i])
		} else if i >= len(right) {
			out = append(out, "- "+left[i])
		} else if left[i] == right[i] {
			out = append(out, "  "+left[i])
		} else {
			out = append(out, "- "+left[i], "+ "+right[i])
		}
	}
	return out
}

func fuzzySimilarity(a, b string) float64 {
	aa, bb := []rune(strings.ToLower(a)), []rune(strings.ToLower(b))
	if len(bb) == 0 {
		return 0
	}
	if strings.Contains(string(aa), string(bb)) {
		return 1
	}
	if len(aa) == 0 {
		return 0
	}
	previous := make([]int, len(bb)+1)
	for j := range previous {
		previous[j] = j
	}
	for i, ra := range aa {
		current := make([]int, len(bb)+1)
		current[0] = i + 1
		for j, rb := range bb {
			cost := 0
			if ra != rb {
				cost = 1
			}
			current[j+1] = min(previous[j+1]+1, current[j]+1, previous[j]+cost)
		}
		previous = current
	}
	distance := previous[len(bb)]
	denominator := len(aa)
	if len(bb) > denominator {
		denominator = len(bb)
	}
	return 1 - float64(distance)/float64(denominator)
}
func inspect(input string) []string {
	out := make([]string, 0, len([]rune(input)))
	for _, r := range input {
		raw := []byte(string(r))
		out = append(out, fmt.Sprintf("%q\tU+%04X\t%s", string(r), r, fmt.Sprintf("% X", raw)))
	}
	return out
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
