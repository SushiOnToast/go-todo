package main

import (
	"fmt"
	"os"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type task struct {
	title  string
	marked bool
}

// MODEL - means the state of the application
type model struct {
	textInput textinput.Model
	tasks     []task
	cursor    int
}

// styles
var (
	containerStyle      = lipgloss.NewStyle().BorderStyle(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#80abc7")).Padding(4)
	taskStyle           = lipgloss.NewStyle().Foreground(lipgloss.Color("#d9d4c5"))
	selectedStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("#80abc7"))
	titleStyle          = lipgloss.NewStyle().Foreground(lipgloss.Color("#80abc7")).Bold(true).Underline(true)
	titleContainerStyle = lipgloss.NewStyle().Align(lipgloss.Center).Width(40).PaddingBottom(1)
	completedStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("#165677")).Strikethrough(true)
	exitTextStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("#165677")).Align(lipgloss.Center).Width(40).PaddingTop(1)
)

func initialModel() model {
	ti := textinput.New()
	ti.Placeholder = "Enter New Task"
	ti.Prompt = "✿ "

	styles := ti.Styles()
	styles.Focused.Text = selectedStyle
	styles.Focused.Prompt = selectedStyle
	styles.Focused.Placeholder = selectedStyle.Faint(true)

	ti.SetStyles(styles)
	ti.SetVirtualCursor(false)
	ti.Focus()

	return model{
		textInput: ti,
		tasks: []task{
			{
				title:  "Task 1",
				marked: false,
			},
			{
				title:  "Task 2",
				marked: false,
			},
			{
				title:  "Task 3",
				marked: false,
			},
		},
		cursor: 0,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit

		case "up":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down":
			if m.cursor < len(m.tasks) {
				m.cursor++
			}
		case "space":
			if m.cursor > 0 {
				m.tasks[m.cursor-1].marked = !m.tasks[m.cursor-1].marked
			}
		case "d":
			if m.cursor > 0 {
				if len(m.tasks) > 1 {
					m.tasks = append(m.tasks[:m.cursor-1], m.tasks[m.cursor:]...)
					m.cursor--
				}

			}
		case "enter":
			if m.cursor == 0 && strings.TrimSpace(m.textInput.Value()) != "" {
				m.tasks = append(m.tasks, task{m.textInput.Value(), false})
				m.textInput.SetValue("")
				m.textInput.Placeholder = "Enter New Task"
			}
		}
	}

	if m.cursor == 0 {
		m.textInput.Focus()
	} else {
		m.textInput.Blur()
	}

	m.textInput, cmd = m.textInput.Update(msg)
	return m, cmd
}

func (m model) View() tea.View {
	s := ""
	style := taskStyle
	for i, task := range m.tasks {
		style = taskStyle
		c := " "
		if m.cursor == i+1 {
			c = "✧"
			style = selectedStyle
		}
		mark := "[ ]"
		if task.marked {
			mark = "[✓]"
			style = completedStyle
		}
		taskText := style.Render(fmt.Sprintf("%s %s", mark, task.title))
		s += fmt.Sprintf("\n%s %s", selectedStyle.Render(c), taskText)
	}

	titleText := selectedStyle.Render("✧.* ") + titleStyle.Render("MY TODO LIST") + selectedStyle.Render(" *.✧")

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		titleContainerStyle.Render(titleText),
		m.textInput.View(),
		s,
		exitTextStyle.Render("\nPress CTRL+C to EXIT"),
	)
	v := tea.NewView(containerStyle.Render(content))
	v.AltScreen = true
	return v
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("There has been an err: \n%s", err)
		os.Exit(1)
	}
}
