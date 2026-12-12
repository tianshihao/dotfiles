package tui

import (
	"fmt"
	"strings"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
)

type navigation struct {
	count                 int
	g                     bool
	searching             bool
	input, query, message string
	// A match near the end of a diff may be below the last scroll position.
	hit     int
	matched bool
}

// Return canonical movement keys so the lists and diff use identical motions.
func (m *model) motion(key string) (string, int) {
	// Some terminals deliver the count and motion in a single event.
	for len(key) > 1 && key[0] >= '0' && key[0] <= '9' && !m.g {
		m.count = min(999999, m.count*10+int(key[0]-'0'))
		key = key[1:]
	}
	if key == "g" && !m.g {
		m.g = true
		return "", 0
	}
	g, count := m.g, m.count
	m.g, m.count = false, 0
	if !g && len(key) == 1 && key[0] >= '0' && key[0] <= '9' {
		m.count = min(999999, count*10+int(key[0]-'0'))
		return "", 0
	}
	if g {
		if key == "g" {
			key = "gg"
		} else if key != "q" && key != "ctrl+c" {
			return "", 0
		}
	}
	switch key {
	case "j":
		key = "down"
	case "k":
		key = "up"
	case "h":
		key = "left"
	case "l":
		key = "right"
	case "ctrl+b":
		key = "pgup"
	case "ctrl+f":
		key = "pgdown"
	case "gg", "G":
		if count > 0 {
			return "line", count
		}
		if key == "G" {
			return "end", 1
		}
		return "home", 1
	default:
		if count > 0 {
			return "", 0
		}
	}
	return key, max(count, 1)
}

func position(key string, count, current, n, page int) int {
	switch key {
	case "up":
		current -= count
	case "down":
		current += count
	case "pgup":
		current -= page
	case "pgdown":
		current += page
	case "ctrl+u":
		current -= max(1, page/2)
	case "ctrl+d":
		current += max(1, page/2)
	case "home":
		current = 0
	case "end":
		current = n - 1
	case "line":
		current = count - 1
	}
	return max(0, min(current, n-1))
}

func (m *model) selectRow(i int) tea.Cmd {
	if m.diffLines != nil {
		m.hit, m.matched = i, true
		m.offset = min(i, max(0, len(m.diffLines)-m.diffPage()))
	} else if m.files {
		m.file = i
	} else if i != m.app {
		m.app = i
		m.resolving, m.notice = "", ""
		return m.reload()
	}
	return nil
}

func (m *model) find(step int) tea.Cmd {
	if m.query == "" {
		return nil
	}
	pos, n := m.app, len(m.apps)
	text := func(i int) string { return m.apps[i] }
	if m.diffLines != nil {
		pos, n = m.offset, len(m.diffLines)
		if m.matched && m.hit < n {
			pos = m.hit
		}
		text = func(i int) string { return m.diffLines[i] }
	} else if m.files {
		pos, n = m.file, len(m.plan.Changes)
		text = func(i int) string { return m.plan.Changes[i].Path }
	}
	needle := strings.ToLower(m.query)
	for k := 1; k <= n; k++ {
		i := (pos + step*k + n) % n
		if strings.Contains(strings.ToLower(text(i)), needle) {
			m.message = fmt.Sprintf("/%s   n next   N previous", m.query)
			return m.selectRow(i)
		}
	}
	m.message = "Not found: " + m.query
	return nil
}

// Consume all keys while editing a search. A query cannot stage or apply changes.
func (m *model) searchKey(v tea.KeyMsg) tea.Cmd {
	switch v.Type {
	case tea.KeyEsc, tea.KeyCtrlC:
		m.searching = false
	case tea.KeyEnter:
		m.searching = false
		if m.input != "" {
			m.query = m.input
		}
		return m.find(1)
	case tea.KeyBackspace, tea.KeyCtrlH:
		r := []rune(m.input)
		if len(r) > 0 {
			m.input = string(r[:len(r)-1])
		}
	case tea.KeyCtrlU:
		m.input = ""
	case tea.KeySpace:
		if len(m.input) < 512 {
			m.input += " "
		}
	case tea.KeyRunes:
		for _, r := range v.Runes {
			if unicode.IsPrint(r) && len(m.input) < 512 {
				m.input += string(r)
			}
		}
	}
	return nil
}
func (m model) footer(keys string) string {
	switch {
	case m.searching:
		return accent.Render("/" + m.input + "▏")
	case m.g || m.count > 0:
		var prefix string
		if m.count > 0 {
			prefix = fmt.Sprint(m.count)
		}
		if m.g {
			prefix += "g"
		}
		return accent.Render(prefix) + "   " + keys
	case m.message != "":
		return m.message
	}
	return keys
}
