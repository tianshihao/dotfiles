// Package tui presents plans supplied by the same engine as the CLI.
package tui

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// Plan is a snapshot. Apply receives the ID of the exact plan the user reviewed.
type Plan struct {
	ID, Target       string
	Blocked, Pending bool
	Changes          []Change
	Diff             func(path string) (string, error)
}

type Change struct {
	Path, Kind, Detail string
}

// Run displays a read-only preview until a user explicitly confirms a change.
func Run(apps []string, preview func(string) (Plan, error), apply func(string, string) (string, error), resolve func(app, id, path, choice string) error) error {
	if len(apps) == 0 {
		return errors.New("no applications enabled on this platform")
	}
	m := model{apps: apps, preview: preview, apply: apply, resolve: resolve, loading: true, width: 80, height: 24}
	_, err := tea.NewProgram(m, tea.WithAltScreen()).Run()
	return err
}

type model struct {
	navigation
	apps                             []string
	preview                          func(string) (Plan, error)
	apply                            func(string, string) (string, error)
	resolve                          func(string, string, string, string) error
	resolving                        string
	width, height                    int
	app, file, generation            int
	files, loading, confirm, writing bool
	plan                             Plan
	failure, notice                  string
	diffText                         string
	diffLines                        []string
	offset                           int
}

type previewed struct {
	generation int
	plan       Plan
	err        error
}

type applied struct {
	note string
	err  error
}

func (m model) Init() tea.Cmd {
	return func() tea.Msg {
		p, err := m.preview(m.apps[m.app])
		return previewed{m.generation, p, err}
	}
}

func (m *model) reload() tea.Cmd {
	m.plan = Plan{}
	m.failure = ""
	m.loading = true
	m.files, m.confirm = false, false
	m.file = 0
	m.generation++
	return m.Init()
}

// Keep dangerous actions visible and collapse identical files into one count.
func summarize(in []Change) []Change {
	out := make([]Change, 0, len(in))
	adopt := 0
	for _, c := range in {
		if c.Kind == "adopt" {
			adopt++
		} else {
			out = append(out, c)
		}
	}
	rank := map[string]int{"conflict": 0, "local": 1, "delete": 2, "update": 3, "create": 4, "selected": 5, "keep": 6}
	sort.SliceStable(out, func(i, j int) bool { return rank[out[i].Kind] < rank[out[j].Kind] })
	if adopt > 0 {
		label := fmt.Sprintf("%d matching files", adopt)
		if adopt == 1 {
			label = "1 matching file"
		}
		out = append(out, Change{Kind: "adopt", Path: label, Detail: "Record the baseline only. File contents stay unchanged."})
	}
	return out
}

func (m model) canApply() bool {
	return !m.loading && !m.writing && m.failure == "" && m.plan.Pending && !m.plan.Blocked && m.plan.ID != ""
}

func (m model) canResolve() bool {
	if !m.files || m.resolve == nil || m.plan.ID == "" || m.file >= len(m.plan.Changes) {
		return false
	}
	c := m.plan.Changes[m.file]
	return c.Kind == "conflict" || c.Kind == "local" || c.Kind == "selected" || strings.Contains(c.Detail, "(selected)")
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = v.Width, v.Height
		if m.diffLines != nil {
			m.wrapDiff()
		}
	case previewed:
		if m.generation != v.generation || !m.loading {
			break
		}
		m.loading = false
		if v.err != nil {
			m.failure = v.err.Error()
		} else {
			m.plan = v.plan
			m.plan.Changes = summarize(v.plan.Changes)
			if m.resolving != "" && len(m.plan.Changes) > 0 {
				m.files = true
				if !m.plan.Blocked {
					for i, c := range m.plan.Changes {
						if c.Path == m.resolving {
							m.file = i
							break
						}
					}
				}
			}
			if m.plan.Pending && !m.plan.Blocked && m.plan.ID == "" {
				m.failure = "Missing plan ID. Refresh before applying."
			}
		}
		m.resolving = ""
	case applied:
		m.writing = false
		if v.err != nil {
			m.resolving = ""
			m.failure = v.err.Error()
			m.plan = Plan{}
			m.files = false
			m.file = 0
		} else {
			m.notice = v.note
			if m.notice == "" {
				m.notice = "Applied successfully."
			}
			cmd := m.reload()
			return m, cmd
		}
	case tea.KeyMsg:
		if m.writing || v.Paste {
			break
		}
		if m.searching {
			cmd := m.searchKey(v)
			return m, cmd
		}
		m.message = ""
		key, count := m.motion(v.String())
		if key == "" {
			break
		}
		if !m.confirm || m.diffLines != nil {
			switch key {
			case "/":
				m.searching, m.input = true, ""
				return m, nil
			case "n", "N":
				step := 1
				if key == "N" {
					step = -1
				}
				cmd := m.find(step)
				return m, cmd
			}
		}
		m.matched = false
		if key == "q" || key == "ctrl+c" {
			return m, tea.Quit
		}
		if m.diffLines != nil {
			m.scrollDiff(key, count)
			break
		}
		if key == "esc" || (m.confirm && key == "n") {
			m.confirm, m.files = false, false
			break
		}
		if m.width < 36 || m.height < 10 {
			break
		}
		switch key {
		case "d":
			if m.canDiff() {
				m.openDiff()
			}
		case "K", "o":
			if !m.confirm && m.canResolve() {
				choice := "keep"
				if key == "o" {
					choice = "repo"
				}
				m.resolving = m.plan.Changes[m.file].Path
				m.writing = true
				return m, func() tea.Msg {
					err := m.resolve(m.apps[m.app], m.plan.ID, m.resolving, choice)
					return applied{"Saved choice for " + m.resolving + ". Review before applying.", err}
				}
			}
		case "r":
			m.resolving = ""
			m.notice = ""
			cmd := m.reload()
			return m, cmd
		case "tab", "right", "left":
			if key == "right" && m.files && m.canDiff() {
				m.openDiff()
			} else if !m.confirm && len(m.plan.Changes) > 0 {
				m.files = key == "right" || (key == "tab" && !m.files)
			}
		case "up", "down", "pgup", "pgdown", "home", "end", "line", "ctrl+u", "ctrl+d":
			start, n := m.app, len(m.apps)
			if m.files {
				start, n = m.file, len(m.plan.Changes)
			}
			next := position(key, count, start, n, m.rows())
			cmd := m.selectRow(next)
			return m, cmd
		case "enter", "a":
			if key == "enter" && m.plan.Blocked && len(m.plan.Changes) > 0 {
				m.files = true
				break
			}
			if m.canApply() && !m.confirm {
				m.notice = ""
				m.confirm, m.files = true, true
				m.file = 0
			}
		case "y":
			if m.confirm && m.canApply() {
				m.writing, m.confirm = true, false
				return m, func() tea.Msg {
					note, err := m.apply(m.apps[m.app], m.plan.ID)
					return applied{note, err}
				}
			}
		}
	}
	return m, nil
}
