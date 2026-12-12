package tui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func feed(m *model, msg tea.Msg) tea.Cmd {
	next, cmd := m.Update(msg)
	*m = next.(model)
	return cmd
}

func press(m *model, k string) tea.Cmd {
	switch k {
	case "tab":
		return feed(m, tea.KeyMsg{Type: tea.KeyTab})
	case "down":
		return feed(m, tea.KeyMsg{Type: tea.KeyDown})
	}
	return feed(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)})
}

func sample() model {
	return model{width: 84, height: 18, apps: []string{"nvim", "vim"}, loading: true, preview: func(app string) (Plan, error) {
		return Plan{ID: app + "-plan", Pending: true, Target: "/config/" + app, Changes: []Change{
			{"unchanged1", "adopt", ""}, {"init.lua", "update", "repo edit"}, {"unchanged2", "adopt", ""}, {"old.lua", "delete", "removed"},
		}}, nil
	}}
}

func TestReview(t *testing.T) {
	m := sample()
	writes := 0
	m.apply = func(app, id string) (string, error) {
		if app != "nvim" || id != "nvim-plan" {
			t.Fatalf("wrong plan %s %s", app, id)
		}
		writes++
		return "", errors.New("stale plan")
	}
	feed(&m, m.Init()())
	if len(m.plan.Changes) != 3 || m.plan.Changes[0].Kind != "delete" {
		t.Fatal(m.plan)
	}
	if press(&m, "y") != nil {
		t.Fatal("unconfirmed write")
	}
	press(&m, "a")
	if v := m.View(); !strings.Contains(v, "old.lua") || !strings.Contains(v, "delete: 1") {
		t.Fatal(v)
	}
	press(&m, "n")
	if press(&m, "y") != nil {
		t.Fatal("cancel ignored")
	}
	press(&m, "a")
	if feed(&m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y"), Paste: true}) != nil {
		t.Fatal("paste confirmed")
	}
	cmd := press(&m, "y")
	if cmd == nil || press(&m, "y") != nil || press(&m, "q") != nil {
		t.Fatal("expected one pending write")
	}
	feed(&m, cmd())
	if writes != 1 || !strings.Contains(m.View(), "stale plan") || m.canApply() {
		t.Fatal(m.View())
	}
}

func TestStalePreview(t *testing.T) {
	m := sample()
	old := m.Init()
	newView := press(&m, "down")
	feed(&m, old())
	if m.canApply() || !m.loading {
		t.Fatal("stale result accepted")
	}
	feed(&m, newView())
	if m.plan.ID != "vim-plan" {
		t.Fatal(m.plan)
	}
}

func TestDiff(t *testing.T) {
	m := sample()
	feed(&m, m.Init()())
	calls := 0
	m.plan.Diff = func(path string) (string, error) {
		calls++
		if path != "old.lua" {
			t.Fatal(path)
		}
		return "--- old.lua\n+++ repo\n@@ -1 +1 @@\n-\x1b[2Jold\n+changed\n" + strings.Repeat(" context line\n", 30) + "last line", nil
	}
	m.file = 2
	press(&m, "d")
	if calls != 0 || m.diffLines != nil {
		t.Fatal("opened aggregate")
	}
	press(&m, "a")
	press(&m, "d")
	v := m.View()
	if calls != 1 || !strings.Contains(v, "+changed") || strings.Contains(v, "\x1b[2J") || strings.Contains(v, "last line") {
		t.Fatal(v)
	}
	for _, k := range []string{"y", "a", "k", "K", "o", "r", "tab"} {
		if press(&m, k) != nil || !m.confirm || m.diffLines == nil {
			t.Fatal(k)
		}
	}
	feed(&m, tea.KeyMsg{Type: tea.KeyEnd})
	if !strings.Contains(m.View(), "last line") {
		t.Fatal(m.View())
	}
	feed(&m, tea.WindowSizeMsg{Width: 36, Height: 10})
	if lipgloss.Width(m.View()) > 36 || lipgloss.Height(m.View()) != 10 {
		t.Fatal(m.View())
	}
	feed(&m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.diffLines != nil || !m.confirm {
		t.Fatal("lost confirmation")
	}
	m.plan.Diff = func(string) (string, error) { return "", errors.New("read failure") }
	press(&m, "d")
	if !strings.Contains(m.View(), "read failure") {
		t.Fatal(m.View())
	}
	press(&m, "d")
	if m.diffLines != nil {
		t.Fatal("failed to close diff")
	}
}

func TestPreviewAndConfirm(t *testing.T) {
	m := sample()
	m.apps = []string{"nvim", "vim", "lazygit", "yazi", "powershell", "windows-terminal"}
	m.preview = func(app string) (Plan, error) {
		return Plan{ID: "snap", Pending: true, Target: "C:/Users/开发者/AppData/Local/nvim", Changes: []Change{
			{"lazy-lock.json", "update", "Use repo (selected)"},
			{"lua/config/lazy.lua", "update", ""},
			{"lua/config/old.lua", "delete", "Previously deployed"},
			{"ginit.vim", "adopt", "Matching content"},
			{"init.lua", "adopt", "Matching content"},
		}}, nil
	}
	m.apply = func(app, id string) (string, error) {
		return "Saved backup 2026-12-12", nil
	}
	feed(&m, m.Init()())
	t.Log("\n" + m.View())
	press(&m, "a")
	t.Log("\n" + m.View())
	refresh := feed(&m, press(&m, "y")())
	if refresh == nil || !m.loading {
		t.Fatal("didn't refresh after apply")
	}
	feed(&m, previewed{generation: m.generation, plan: Plan{ID: "after"}})
	if !strings.Contains(m.View(), "Saved backup") {
		t.Fatal(m.View())
	}
	if s := targetPath(strings.Repeat("用户/", 16)+"init.lua", 32); !strings.HasSuffix(s, "init.lua") || lipgloss.Width(s) > 32 {
		t.Fatal(s)
	}
}

func TestDecisions(t *testing.T) {
	m := sample()
	selected := ""
	m.preview = func(string) (Plan, error) {
		c := Change{"local.lua", "conflict", "differs"}
		if selected == "keep" {
			c.Kind = "selected"
		}
		if selected == "repo" {
			c.Kind = "update"
			c.Detail = "Use repo (selected)"
		}
		return Plan{ID: "snap", Blocked: selected == "", Pending: true, Changes: []Change{c}}, nil
	}
	m.resolve = func(app, id, path, choice string) error {
		if app != "nvim" || id != "snap" || path != "local.lua" {
			t.Fatal("incorrect resolution request")
		}
		selected = choice
		return nil
	}
	feed(&m, m.Init()())
	press(&m, "a")
	if m.confirm || press(&m, "y") != nil {
		t.Fatal("blocked plan accepted")
	}
	press(&m, "tab")
	if cmd := press(&m, "k"); cmd != nil || m.writing || selected != "" {
		t.Fatal("lowercase k must only navigate, even at the first conflict")
	}
	for _, k := range []string{"K", "o", "K"} {
		if !strings.Contains(m.View(), "keep local") {
			t.Fatal(m.View())
		}
		save := press(&m, k)
		if save == nil || !m.writing {
			t.Fatal("missing decision")
		}
		refresh := feed(&m, save())
		if (k == "K" && selected != "keep") || (k == "o" && selected != "repo") {
			t.Fatalf("%s selected %s", k, selected)
		}
		feed(&m, refresh())
		if !m.canApply() || !m.files || m.confirm {
			t.Fatal(m.View())
		}
	}
}

func TestVimNavigation(t *testing.T) {
	m := sample()
	feed(&m, m.Init()())
	for _, step := range []struct {
		key string
		app int
	}{{"j", 1}, {"k", 0}} {
		cmd := press(&m, step.key)
		if cmd == nil || m.app != step.app || m.writing {
			t.Fatalf("%s: app index %d", step.key, m.app)
		}
		feed(&m, cmd())
	}
	m.resolve = func(string, string, string, string) error {
		t.Fatal("motion staged a decision")
		return nil
	}
	m.plan.Changes = make([]Change, 60)
	for i := range m.plan.Changes {
		m.plan.Changes[i] = Change{Path: "conflict.lua", Kind: "conflict"}
	}
	press(&m, "l")
	if !m.files {
		t.Fatal("l did not enter file list")
	}
	press(&m, "j")
	if m.file != 1 {
		t.Fatal("j did not move down")
	}
	if cmd := press(&m, "k"); cmd != nil || m.file != 0 || m.writing {
		t.Fatal("k must only move up on a conflict")
	}
	press(&m, "G")
	if m.file != len(m.plan.Changes)-1 {
		t.Fatal("G did not reach last file")
	}
	press(&m, "g")
	press(&m, "g")
	if m.file != 0 {
		t.Fatal("gg did not reach first file")
	}
	checkVimPaging(t, &m, m.rows(), func() int { return m.file })
	press(&m, "h")
	if m.files {
		t.Fatal("h did not return to apps")
	}
	feed(&m, press(&m, "j")())
	press(&m, "g")
	feed(&m, tea.KeyMsg{Type: tea.KeyEsc})
	press(&m, "g")
	if m.app != 1 {
		t.Fatal("Esc did not cancel the pending g")
	}
	press(&m, "g")
	if m.app != 0 {
		t.Fatal("gg did not reach first app")
	}
}

func checkVimPaging(t *testing.T, m *model, page int, pos func() int) {
	t.Helper()
	feed(m, tea.KeyMsg{Type: tea.KeyCtrlD})
	if pos() < page/2 || pos() > (page+1)/2 {
		t.Fatalf("Ctrl+d moved to %d, page size %d", pos(), page)
	}
	feed(m, tea.KeyMsg{Type: tea.KeyCtrlU})
	if pos() != 0 {
		t.Fatalf("Ctrl+u left position %d", pos())
	}
	feed(m, tea.KeyMsg{Type: tea.KeyCtrlF})
	if pos() != page {
		t.Fatalf("Ctrl+f moved to %d, want %d", pos(), page)
	}
	feed(m, tea.KeyMsg{Type: tea.KeyCtrlB})
	if pos() != 0 {
		t.Fatalf("Ctrl+b left position %d", pos())
	}
}

func TestVimDiffNavigation(t *testing.T) {
	m := sample()
	feed(&m, m.Init()())
	m.plan.Diff = func(string) (string, error) { return strings.Repeat("line\n", 60) + "last line", nil }
	press(&m, "l")
	press(&m, "d")
	press(&m, "j")
	if m.offset != 1 || m.file != 0 {
		t.Fatal("j should scroll only the diff")
	}
	press(&m, "k")
	if m.offset != 0 || m.writing {
		t.Fatal("k should scroll only the diff")
	}
	checkVimPaging(t, &m, m.height-3, func() int { return m.offset })
	press(&m, "G")
	if !strings.Contains(m.View(), "last line") {
		t.Fatal("G did not reach last line")
	}
	press(&m, "g")
	press(&m, "g")
	if m.offset != 0 || m.diffLines == nil {
		t.Fatal("gg did not return to first diff line")
	}
}

func TestLayout(t *testing.T) {
	m := sample()
	feed(&m, m.Init()())
	m.plan.Changes[0].Path = strings.Repeat("中文", 55) + "\x1b[H"
	for _, w := range []int{36, 65, 66, 80, 120} {
		for _, h := range []int{10, 22, 40} {
			feed(&m, tea.WindowSizeMsg{Width: w, Height: h})
			for _, focus := range []bool{true, false} {
				m.files = focus
				v := m.View()
				if lipgloss.Width(v) > w || lipgloss.Height(v) != h || strings.Contains(v, "\x1b[H") {
					t.Fatalf("%dx%d\n%s", w, h, v)
				}
			}
		}
	}
}
