package main

import (
	"fmt"
	"os"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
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

func initialModel() model {
	ti := textinput.New()
	ti.Placeholder = "Enter The Task"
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
				m.tasks = append(m.tasks[:m.cursor-1], m.tasks[m.cursor:]...)
				m.cursor--
			}
		case "enter":
			if m.cursor == 0 {
				m.tasks = append(m.tasks, task{m.textInput.Value(), false})
				m.textInput.SetValue("")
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
	for i, task := range m.tasks {
		c := " "
		if m.cursor == i+1 {
			c = ">"
		}
		mark := "[ ]"
		if task.marked {
			mark = "[x]"
		}
		s += fmt.Sprintf("\n%s %d. %s %s", c, i+1, mark, task.title)
	}

	return tea.NewView("TODO" + m.textInput.View() + s + "\n Press CTRL+C to EXIT")
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("There has been an err: \n%s", err)
		os.Exit(1)
	}

}
