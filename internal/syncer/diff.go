package syncer

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/pmezard/go-difflib/difflib"
)

// Diff always uses the exact bytes shown in this plan, not a later disk read.
func (p *Plan) Diff(k string) (string, error) {
	x, ok := p.entries[k]
	if !ok {
		return "", fmt.Errorf("unknown file %q", k)
	}
	if same(x.src, x.dst) {
		return "Matches (ignoring CRLF).", nil
	}
	for _, b := range [][]byte{x.src, x.dst} {
		if !utf8.Valid(b) || bytes.IndexByte(b, 0) >= 0 {
			return "", errors.New("binary file: no text preview")
		}
		if len(b) > 1<<20 || bytes.Count(b, []byte("\n")) > 10000 {
			return "", errors.New("file too large for interactive preview")
		}
	}
	lines := func(b []byte) []string {
		if b == nil {
			return nil
		}
		s := strings.ReplaceAll(string(b), "\r\n", "\n")
		parts := strings.SplitAfter(s, "\n")
		if parts[len(parts)-1] == "" {
			parts = parts[:len(parts)-1]
		} else {
			parts[len(parts)-1] += "\n\\ No newline at end of file\n"
		}
		return parts
	}
	out, err := difflib.GetUnifiedDiffString(difflib.UnifiedDiff{A: lines(x.dst), B: lines(x.src), FromFile: "local/" + k, ToFile: "repo/" + k, Context: 3})
	if err == nil && out == "" {
		out = "Empty file (created or removed)."
	}
	return strings.Map(func(r rune) rune {
		if r != '\n' && r != '\t' && unicode.IsControl(r) {
			return '�'
		}
		return r
	}, out), err
}
