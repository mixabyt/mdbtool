package cmd

import (
	"errors"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// errSelectionAborted повертається, коли користувач закрив селектор без вибору.
var errSelectionAborted = errors.New("вибір скасовано")

var (
	gridTitleStyle  = lipgloss.NewStyle().Bold(true)
	gridCursorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("170")).Bold(true)
	gridHelpStyle   = lipgloss.NewStyle().Faint(true).MarginTop(1)
	gridColPadding  = 4 // відступ між колонками
)

// gridSelector — сітковий селектор зі списку рядків і навігацією стрілками.
type gridSelector struct {
	title    string
	items    []string
	cols     int
	colWidth int
	cursor   int
	chosen   string
	aborted  bool
}

func newGridSelector(title string, items []string) gridSelector {
	maxWidth := 0
	for _, it := range items {
		if w := lipgloss.Width(it); w > maxWidth {
			maxWidth = w
		}
	}
	return gridSelector{
		title:    title,
		items:    items,
		cols:     1,                             // оновиться з WindowSizeMsg
		colWidth: maxWidth + 2 + gridColPadding, // +2 на маркер курсора "> "
	}
}

func (m gridSelector) Init() tea.Cmd { return nil }

func (m gridSelector) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		cols := msg.Width / m.colWidth
		if cols < 1 {
			cols = 1
		}
		m.cols = cols
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q", "esc":
			m.aborted = true
			return m, tea.Quit
		case "enter", " ":
			m.chosen = m.items[m.cursor]
			return m, tea.Quit
		case "left", "h":
			if m.cursor > 0 {
				m.cursor--
			}
		case "right", "l":
			if m.cursor < len(m.items)-1 {
				m.cursor++
			}
		case "up", "k":
			if m.cursor-m.cols >= 0 {
				m.cursor -= m.cols
			}
		case "down", "j":
			if m.cursor+m.cols < len(m.items) {
				m.cursor += m.cols
			}
		}
	}
	return m, nil
}

func (m gridSelector) View() string {
	if m.chosen != "" || m.aborted {
		return ""
	}

	var b strings.Builder
	b.WriteString(gridTitleStyle.Render(m.title))
	b.WriteString("\n\n")

	cell := lipgloss.NewStyle().Width(m.colWidth)
	for i, it := range m.items {
		text := "  " + it
		if i == m.cursor {
			text = gridCursorStyle.Render("> " + it)
		}
		b.WriteString(cell.Render(text))
		if (i+1)%m.cols == 0 {
			b.WriteString("\n")
		}
	}
	if len(m.items)%m.cols != 0 {
		b.WriteString("\n")
	}

	b.WriteString(gridHelpStyle.Render("↑/↓/←/→ рух • enter вибрати • q вихід"))
	return b.String()
}

// selectFromList показує сітковий селектор і повертає вибраний рядок.
// Якщо користувач скасував вибір — повертає errSelectionAborted.
func selectFromList(title string, items []string) (string, error) {
	res, err := tea.NewProgram(newGridSelector(title, items)).Run()
	if err != nil {
		return "", err
	}
	final := res.(gridSelector)
	if final.aborted {
		return "", errSelectionAborted
	}
	return final.chosen, nil
}
