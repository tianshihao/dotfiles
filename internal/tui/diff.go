package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

func (m model) canDiff() bool {
	return m.plan.Diff != nil && m.file < len(m.plan.Changes) && m.plan.Changes[m.file].Kind != "adopt"
}

// The engine computes the diff from its immutable preview only on request.
func (m *model) openDiff() {
	text, err := m.plan.Diff(m.plan.Changes[m.file].Path)
	if err != nil {
		text = "Cannot show diff. " + err.Error()
	} else if text == "" {
		text = "No differences."
	}
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	for i, s := range lines {
		lines[i] = clean(strings.ReplaceAll(strings.TrimSuffix(s, "\r"), "\t", "    "))
	}
	m.diffText = strings.Join(lines, "\n")
	m.offset = 0
	m.wrapDiff()
}

func (m *model) wrapDiff() {
	m.diffLines = strings.Split(ansi.Hardwrap(m.diffText, max(m.width, 36), true), "\n")
	m.scrollDiff("", 1)
}

// All keys pass through this gate while viewing a diff, including apply keys.
func (m model) diffPage() int { return max(1, m.height-3) }
func (m *model) scrollDiff(key string, count int) {
	if key == "esc" || key == "d" || key == "left" {
		m.diffLines = nil
		m.diffText = ""
		m.offset = 0
		return
	}
	page := m.diffPage()
	m.offset = position(key, count, m.offset, len(m.diffLines)-page+1, page)
}
func (m model) diffView() string {
	w := m.width
	header := fmt.Sprintf("Diff  %d/%d  ", m.offset+1, len(m.diffLines))
	lines := []string{accent.Render(header) + targetPath(m.plan.Changes[m.file].Path, max(1, w-len(header))), muted.Render(strings.Repeat("─", w))}
	for i := m.offset; i < m.offset+m.height-3; i++ {
		line := ""
		if i < len(m.diffLines) {
			line = m.diffLines[i]
			switch {
			case m.matched && i == m.hit:
				line = accent.Reverse(true).Render(line)
			case strings.HasPrefix(line, "+"):
				line = success.Render(line)
			case strings.HasPrefix(line, "-"):
				line = danger.Render(line)
			case strings.HasPrefix(line, "@@"):
				line = accent.Render(line)
			}
		}
		lines = append(lines, clip(line, w))
	}
	lines = append(lines, clip(m.footer("h/Esc back  j/k scroll  / find  gg/G  ^u/^d half page"), w))
	return strings.Join(lines, "\n")
}
