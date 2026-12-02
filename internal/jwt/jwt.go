// Package jwt decodes JSON Web Tokens locally. It does not verify them.
package jwt

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Token is a decoded JWT.
type Token struct {
	Header  map[string]any
	Payload map[string]any
	HasSig  bool
}

func decodePart(p string, into *map[string]any) error {
	b, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(p, "="))
	if err != nil {
		return fmt.Errorf("not valid base64url: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	if err := dec.Decode(into); err != nil {
		return fmt.Errorf("not valid JSON: %w", err)
	}
	return nil
}

// Decode splits and decodes a token. A leading "Bearer " is allowed.
func Decode(s string) (*Token, error) {
	s = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(s), "Bearer "))
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("a JWT has three dot-separated parts, this has %d", len(parts))
	}
	t := &Token{HasSig: parts[2] != ""}
	if err := decodePart(parts[0], &t.Header); err != nil {
		return nil, fmt.Errorf("header: %w", err)
	}
	if err := decodePart(parts[1], &t.Payload); err != nil {
		return nil, fmt.Errorf("payload: %w", err)
	}
	return t, nil
}

func claimTime(m map[string]any, k string) (time.Time, bool) {
	n, ok := m[k].(json.Number)
	if !ok {
		return time.Time{}, false
	}
	f, err := n.Float64()
	if err != nil {
		return time.Time{}, false
	}
	return time.Unix(int64(f), 0).UTC(), true
}

// Times describes exp, nbf and iat relative to now.
func (t *Token) Times(now time.Time) []string {
	var out []string
	for _, k := range []string{"iat", "nbf", "exp"} {
		ts, ok := claimTime(t.Payload, k)
		if !ok {
			continue
		}
		note := ""
		switch k {
		case "exp":
			if now.After(ts) {
				note = "  EXPIRED " + round(now.Sub(ts)) + " ago"
			} else {
				note = "  expires in " + round(ts.Sub(now))
			}
		case "nbf":
			if now.Before(ts) {
				note = "  NOT VALID YET, starts in " + round(ts.Sub(now))
			}
		}
		out = append(out, fmt.Sprintf("%s  %s%s", k, ts.Format(time.RFC3339), note))
	}
	return out
}

func round(d time.Duration) string {
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%dh%dm", int(d.Hours()), int(d.Minutes())%60)
	}
	return fmt.Sprintf("%dd", int(d.Hours()/24))
}

// Pretty indents a decoded object with sorted keys.
func Pretty(m map[string]any) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false) // keep <, > and & as they are in the token
	enc.SetIndent("", "  ")
	if err := enc.Encode(m); err != nil {
		return "{}"
	}
	return strings.TrimRight(buf.String(), "\n")
}
