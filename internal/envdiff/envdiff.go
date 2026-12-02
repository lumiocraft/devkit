// Package envdiff compares two .env files by key, without printing secrets.
package envdiff

import (
	"bufio"
	"sort"
	"strings"
)

// Parse reads KEY=VALUE lines. Comments, blank lines and a leading "export "
// are skipped; matching single or double quotes around a value are removed.
func Parse(text string) map[string]string {
	out := map[string]string{}
	sc := bufio.NewScanner(strings.NewReader(text))
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		if q, ok := quotedWithComment(v); ok {
			v = q
		} else if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0] {
			v = v[1 : len(v)-1]
		} else if i := strings.Index(v, " #"); i >= 0 {
			v = strings.TrimSpace(v[:i])
		}
		if k != "" {
			out[k] = v
		}
	}
	return out
}

// quotedWithComment handles A="x" # note: a quoted value followed by nothing
// or a comment. It returns the text inside the quotes.
func quotedWithComment(v string) (string, bool) {
	if len(v) < 2 || (v[0] != '"' && v[0] != '\'') {
		return "", false
	}
	end := strings.IndexByte(v[1:], v[0])
	if end < 0 {
		return "", false
	}
	rest := strings.TrimSpace(v[end+2:])
	if rest == "" || strings.HasPrefix(rest, "#") {
		return v[1 : end+1], true
	}
	return "", false
}

// Result lists keys by how the two files relate.
type Result struct {
	OnlyA, OnlyB, Different, Same []string
	EmptyA, EmptyB                []string // keys present but with an empty value
}

// Compare diffs two parsed files.
func Compare(a, b map[string]string) Result {
	var r Result
	for k, va := range a {
		vb, ok := b[k]
		switch {
		case !ok:
			r.OnlyA = append(r.OnlyA, k)
		case va != vb:
			r.Different = append(r.Different, k)
		default:
			r.Same = append(r.Same, k)
		}
		if va == "" {
			r.EmptyA = append(r.EmptyA, k)
		}
		if ok && vb == "" {
			r.EmptyB = append(r.EmptyB, k)
		}
	}
	for k := range b {
		if _, ok := a[k]; !ok {
			r.OnlyB = append(r.OnlyB, k)
			if b[k] == "" {
				r.EmptyB = append(r.EmptyB, k)
			}
		}
	}
	for _, s := range [][]string{r.OnlyA, r.OnlyB, r.Different, r.Same, r.EmptyA, r.EmptyB} {
		sort.Strings(s)
	}
	return r
}
