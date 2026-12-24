package app

import (
	"encoding/csv"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// Table is a parsed CSV document.
type Table struct {
	Head []string
	Rows [][]string
}

// ParseTable reads CSV text with a header row. It accepts comma, semicolon and tab.
func ParseTable(s string) (*Table, error) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "\ufeff")
	first, _, _ := strings.Cut(s, "\n")
	r := csv.NewReader(strings.NewReader(s))
	for _, c := range []rune{';', '\t'} {
		if strings.Count(first, string(c)) > strings.Count(first, string(r.Comma)) {
			r.Comma = c
		}
	}
	r.FieldsPerRecord, r.TrimLeadingSpace, r.LazyQuotes = -1, true, true
	rec, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rec) < 2 {
		return nil, errors.New("add a header row and at least one data row")
	}
	if len(rec) > 50001 {
		return nil, errors.New("a table can have up to 50,000 rows")
	}
	t := &Table{Head: rec[0]}
	for i, h := range t.Head {
		if t.Head[i] = strings.TrimSpace(h); t.Head[i] == "" {
			t.Head[i] = fmt.Sprintf("Column %d", i+1)
		}
	}
	for _, x := range rec[1:] {
		for len(x) < len(t.Head) {
			x = append(x, "")
		}
		t.Rows = append(t.Rows, x[:len(t.Head)])
	}
	return t, nil
}

func number(s string) (float64, bool) {
	s = strings.NewReplacer(",", "", "$", "", "€", "", "£", "", "%", "", " ", "").Replace(s)
	v, err := strconv.ParseFloat(s, 64)
	return v, err == nil && !math.IsInf(v, 0) && !math.IsNaN(v)
}

// Column finds a column by name, ignoring case.
func (t *Table) Column(name string) int {
	for i, h := range t.Head {
		if strings.EqualFold(strings.TrimSpace(h), strings.TrimSpace(name)) {
			return i
		}
	}
	return -1
}

// Numeric reports whether every filled cell of a column is a number.
func (t *Table) Numeric(c int) bool {
	n := 0
	for _, r := range t.Rows {
		if strings.TrimSpace(r[c]) == "" {
			continue
		}
		if _, ok := number(r[c]); !ok {
			return false
		}
		n++
	}
	return n > 0
}

func format(v float64) string {
	return strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64)
}

// Describe summarises every column.
func (t *Table) Describe() string {
	out := []string{fmt.Sprintf("%d rows, %d columns", len(t.Rows), len(t.Head)), ""}
	for c, h := range t.Head {
		if t.Numeric(c) {
			sum, lo, hi, n := 0.0, math.Inf(1), math.Inf(-1), 0
			for _, r := range t.Rows {
				if v, ok := number(r[c]); ok {
					sum, lo, hi, n = sum+v, math.Min(lo, v), math.Max(hi, v), n+1
				}
			}
			out = append(out, fmt.Sprintf("- **%s**: total %s, average %s, lowest %s, highest %s", h, format(sum), format(sum/float64(n)), format(lo), format(hi)))
			continue
		}
		seen, empty := map[string]bool{}, 0
		for _, r := range t.Rows {
			if v := strings.TrimSpace(r[c]); v == "" {
				empty++
			} else {
				seen[v] = true
			}
		}
		l := fmt.Sprintf("- **%s**: %d different values", h, len(seen))
		if empty > 0 {
			l += fmt.Sprintf(", %d empty", empty)
		}
		out = append(out, l)
	}
	return strings.Join(out, "\n")
}

// Group is one line of a grouped total.
type Group struct {
	Key        string
	Count      int
	Sum, Share float64
}

// GroupBy totals measure for each value of by. Measure -1 counts rows.
func (t *Table) GroupBy(by, measure int) []Group {
	m, total := map[string]*Group{}, 0.0
	for _, r := range t.Rows {
		k := strings.TrimSpace(r[by])
		if k == "" {
			k = "(empty)"
		}
		if m[k] == nil {
			m[k] = &Group{Key: k}
		}
		v := 1.0
		if measure >= 0 {
			v, _ = number(r[measure])
		}
		m[k].Count++
		m[k].Sum += v
		total += v
	}
	out := []Group{}
	for _, g := range m {
		if total != 0 {
			g.Share = g.Sum / total * 100
		}
		out = append(out, *g)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Sum != out[j].Sum {
			return out[i].Sum > out[j].Sum
		}
		return out[i].Key < out[j].Key
	})
	return out
}
