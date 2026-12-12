package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestCountAndSearch(t *testing.T) {
	m := sample()
	feed(&m, m.Init()())
	press(&m, "l")
	press(&m, "2")
	press(&m, "j")
	if m.file != 2 {
		t.Fatal("counted j", m.file)
	}
	press(&m, "1G")
	if m.file != 0 {
		t.Fatal("line jump", m.file)
	}
	press(&m, "/")
	press(&m, "LUA")
	feed(&m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.file != 1 {
		t.Fatal("search", m.file)
	}
	press(&m, "n")
	if m.file != 0 {
		t.Fatal("wrap", m.file)
	}
	press(&m, "N")
	if m.file != 1 {
		t.Fatal("previous", m.file)
	}
	m.plan.Diff = func(string) (string, error) { return "first\nsecond\nneedle\nneedle", nil }
	press(&m, "l")
	press(&m, "/")
	press(&m, "needle")
	feed(&m, tea.KeyMsg{Type: tea.KeyEnter})
	if !m.matched || m.hit != 2 {
		t.Fatal("diff search", m.hit)
	}
	press(&m, "n")
	if m.hit != 3 {
		t.Fatal("diff repeat", m.hit)
	}
	press(&m, "h")
	if m.diffLines != nil || !m.files {
		t.Fatal("return to files")
	}
	press(&m, "h")
	press(&m, "/")
	press(&m, "vim")
	cmd := feed(&m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.app != 1 || cmd == nil {
		t.Fatal("app search")
	}
	feed(&m, cmd())
	if m.plan.ID != "vim-plan" {
		t.Fatal(m.plan)
	}
}

func TestSearchDoesNotExecuteCommands(t *testing.T) {
	m := sample()
	feed(&m, m.Init()())
	m.resolve = func(string, string, string, string) error { t.Fatal("unexpected resolve"); return nil }
	m.plan.Changes[0].Kind = "conflict"
	press(&m, "l")
	press(&m, "/")
	for _, r := range "ayKoqlkj" {
		if press(&m, string(r)) != nil || !m.searching || m.confirm || m.writing || m.file != 0 {
			t.Fatal("key escaped search", r)
		}
	}
	feed(&m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.searching || !m.files {
		t.Fatal("cancel search")
	}
}
