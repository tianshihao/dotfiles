package tui

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func tone(light, dark string) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: light, Dark: dark})
}

var (
	accent  = tone("#005DA7", "#84CBFF").Bold(true)
	warn    = tone("#A24800", "#FFC875").Bold(true)
	danger  = tone("#AA1E34", "#FF9099").Bold(true)
	success = tone("#006754", "#64D9AD")
	muted   = tone("#536170", "#99A6BA")
)

func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if !unicode.IsPrint(r) {
			return ' '
		}
		return r
	}, s)
}

func clip(s string, w int) string { return ansi.Truncate(s, w, "…") }

// Keep the filename visible when the absolute path is wider than the terminal.
func targetPath(path string, w int) string {
	s := clean(path)
	if n := lipgloss.Width(s); n > w {
		left := w / 3
		return ansi.Truncate(s, left, "") + "…" + ansi.TruncateLeft(s, n-(w-left-1), "")
	}
	return s
}

func (m model) status() string {
	switch {
	case m.writing && m.resolving != "":
		return warn.Render("Saving choice…")
	case m.writing:
		return warn.Render("Applying…")
	case m.loading:
		return muted.Render("Scanning…")
	case m.failure != "":
		return danger.Render("Error")
	case m.confirm:
		return warn.Render("Confirm")
	case m.plan.Blocked:
		return danger.Render("Blocked")
	case m.plan.Pending:
		return success.Render("Ready")
	default:
		return success.Render("No pending writes")
	}
}

func (m model) rows() int       { return max(1, m.height-6-m.detailRows()) }
func (m model) detailRows() int { return min(5, max(2, m.height/5)) }

func (m model) description() (string, string) {
	switch {
	case m.failure != "":
		return danger.Render(clean(m.failure)), "r refresh   q quit"
	case m.writing && m.resolving != "":
		return "Saving your choice. Files stay unchanged until you apply.", ""
	case m.writing:
		return "Applying the reviewed plan. Please wait.", ""
	case m.loading:
		return "Comparing files…", "j/k apps   q quit"
	}
	keys := "j/k apps  l files  / find  r refresh  q quit"
	if m.files {
		keys = "j/k files  h apps  / find  r refresh  q quit"
	}
	if m.width < 60 {
		keys = "hjkl move  / find  r refresh  q quit"
	}
	if m.canApply() {
		if m.width < 60 {
			keys = "hjkl  / find  a review  r  q quit"
		} else {
			keys = "a review   " + keys
		}
	}
	hint := success.Render(clean(m.notice))
	if m.confirm {
		keys = warn.Render("y apply   n cancel   j/k files")
		del := 0
		for _, c := range m.plan.Changes {
			if c.Kind == "delete" {
				del++
			}
		}
		hint = warn.Render(fmt.Sprintf("Apply %s? Files to delete: %d", clean(m.apps[m.app]), del))
	} else if m.canResolve() {
		hint = warn.Render("K keep local   o use repo")
		if m.width >= 60 {
			hint += muted.Render("   Saved until you apply")
		}
	} else if m.plan.Blocked {
		if m.resolve != nil && len(m.plan.Changes) > 0 {
			hint = warn.Render("Select a conflict with j/k.")
			if !m.files {
				hint = warn.Render("Press l to review conflicts.")
			}
		} else {
			hint = warn.Render("Resolve with dotctl resolve " + clean(m.apps[m.app]) + " <path> --keep or --repo")
		}
	}
	if len(m.plan.Changes) == 0 {
		if hint == "" {
			hint = "Nothing to apply."
		}
		return hint, keys
	}
	c := m.plan.Changes[m.file]
	if m.canDiff() {
		if m.width >= 62 {
			keys += "   d diff"
		} else if m.confirm {
			keys = "y apply  n cancel  d diff"
		} else {
			keys = "hjkl  / find  d diff  r  q quit"
			if m.canApply() {
				keys = "hjkl  / find  d diff  a review  r  q"
			}
		}
	}
	info := clean(c.Path)
	if c.Detail != "" {
		info += "  ·  " + clean(c.Detail)
	}
	if hint != "" {
		info = hint + "\n" + info
	}
	return info, keys
}

func paint(kind string) lipgloss.Style {
	switch kind {
	case "conflict", "delete":
		return danger
	case "update", "local":
		return warn
	case "create", "selected":
		return success
	}
	return muted
}

func marker(selected, focused bool) string {
	if !selected {
		return "  "
	}
	if focused {
		return accent.Render("▸ ")
	}
	return muted.Render("• ")
}

func (m model) View() string {
	w := m.width
	if w < 36 || m.height < 10 {
		return clip("Resize to 36 × 10 or larger", max(w, 1))
	}
	if m.diffLines != nil {
		return m.diffView()
	}
	lines := []string{
		clip(accent.Render("dotctl")+"  "+m.status()+"  "+clean(m.apps[m.app]), w),
		clip(muted.Render("To  ")+targetPath(m.plan.Target, w-4), w),
		muted.Render(strings.Repeat("─", w)),
	}
	// Narrow terminals show only the focused list.
	showApps, showFiles := w >= 66 || !m.files, w >= 66 || m.files
	side := 0
	if showApps && showFiles {
		side = min(28, w/3)
	}
	row := func(left, right string) {
		if side != 0 {
			left = clip(left, side-2)
			lines = append(lines, left+strings.Repeat(" ", side-lipgloss.Width(left))+clip(right, w-side))
		} else if showApps {
			lines = append(lines, clip(left, w))
		} else {
			lines = append(lines, clip(right, w))
		}
	}
	label := func(name string, active bool, idx, n int) string {
		if n > 0 {
			name += fmt.Sprintf("  %d/%d", idx+1, n)
		}
		if active {
			return accent.Render(name)
		}
		return muted.Render(name)
	}
	row(label("Apps", !m.files, m.app, len(m.apps)), label("Plan", m.files, m.file, len(m.plan.Changes)))
	for i := 0; i < m.rows(); i++ {
		var left, right string
		index := func(cursor, n int) int { return i + max(0, min(cursor-m.rows()/2, n-m.rows())) }
		if j := index(m.app, len(m.apps)); j < len(m.apps) {
			left = marker(j == m.app, !m.files) + clean(m.apps[j])
		}
		if j := index(m.file, len(m.plan.Changes)); j < len(m.plan.Changes) {
			c := m.plan.Changes[j]
			right = marker(j == m.file, m.files) + paint(c.Kind).Render(fmt.Sprintf("%-9s", clean(c.Kind))) + clean(c.Path)
		}
		row(left, right)
	}
	lines = append(lines, muted.Render(strings.Repeat("─", w)))
	desc, keys := m.description()
	wrapped := strings.Split(lipgloss.NewStyle().Width(w).Render(desc), "\n")
	for i := 0; i < m.detailRows(); i++ {
		line := ""
		if i < len(wrapped) {
			line = wrapped[i]
		}
		if i == m.detailRows()-1 && len(wrapped) > m.detailRows() {
			line = clip(strings.TrimSpace(line), w-1) + "…"
		}
		lines = append(lines, line)
	}
	lines = append(lines, clip(m.footer(keys), w))
	return strings.Join(lines, "\n")
}
