package tui

import (
	"context"

	tea "charm.land/bubbletea/v2"
	"github.com/j8y44/OPS/internal/docker"
)

var sections = []string{"Overview", "Docker", "Pipelines", "Kubernetes", "Security", "Settings"}

type Model struct {
	cursor        int
	selected      int
	width         int
	height        int
	help          bool
	dockerLoaded  bool
	dockerBusy    bool
	dockerErr     string
	dockerData    docker.Snapshot
	dockerCursor  int
	dockerAction  string
	dockerOutput  string
}

func New() Model              { return Model{} }
func (m Model) Init() tea.Cmd { return nil }

func (m Model) dockerCommand() tea.Cmd {
	return func() tea.Msg {
		client, err := docker.New()
		if err != nil {
			return dockerResultMsg{err: err}
		}
		snapshot, err := client.Snapshot(context.Background())
		return dockerResultMsg{snapshot: snapshot, err: err}
	}
}

func (m Model) dockerOperationCommand(action, containerID string) tea.Cmd {
	return func() tea.Msg {
		client, err := docker.New()
		if err != nil {
			return dockerActionResultMsg{action: action, err: err}
		}
		var output string
		switch action {
		case "inspect":
			output, err = client.Inspect(context.Background(), containerID)
		case "logs":
			output, err = client.Logs(context.Background(), containerID)
		default:
			err = nil
		}
		return dockerActionResultMsg{action: action, output: output, err: err}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case dockerResultMsg:
		m.dockerBusy = false
		m.dockerLoaded = true
		if msg.err != nil {
			m.dockerErr = msg.err.Error()
			m.dockerData = docker.Snapshot{}
		} else {
			m.dockerErr = ""
			m.dockerData = msg.snapshot
			m.dockerCursor = min(m.dockerCursor, max(0, len(msg.snapshot.Containers)-1))
		}
	case dockerActionResultMsg:
		m.dockerBusy = false
		m.dockerAction = msg.action
		if msg.err != nil {
			m.dockerOutput = "REQUEST FAILED\n\n" + msg.err.Error()
		} else {
			m.dockerOutput = msg.output
		}
	case tea.WindowSizeMsg:
		m.width, m.height = max(0, msg.Width), max(0, msg.Height)
	case tea.KeyPressMsg:
		key := msg.String()
		if key == "ctrl+c" || key == "q" {
			return m, tea.Quit
		}
		if key == "?" {
			m.help = !m.help
			return m, nil
		}
		if m.help {
			if key == "esc" {
				m.help = false
			}
			return m, nil
		}
		if m.selected == 1 && m.dockerLoaded && m.dockerOutput == "" {
			switch key {
			case "up", "k":
				m.dockerCursor = max(0, m.dockerCursor-1)
				return m, nil
			case "down", "j":
				m.dockerCursor = min(max(0, len(m.dockerData.Containers)-1), m.dockerCursor+1)
				return m, nil
			case "i", "g":
				if len(m.dockerData.Containers) == 0 {
					m.dockerOutput = "No containers are available. Refresh Docker discovery and try again."
					return m, nil
				}
				action := "inspect"
				if key == "g" {
					action = "logs"
				}
				container := m.dockerData.Containers[m.dockerCursor]
				m.dockerBusy = true
				m.dockerAction = action
				m.dockerOutput = ""
				return m, m.dockerOperationCommand(action, container.ID)
			}
		}
		switch key {
		case "up", "k", "left", "h":
			m.cursor = max(0, m.cursor-1)
		case "down", "j", "right", "l":
			m.cursor = min(len(sections)-1, m.cursor+1)
		case "tab":
			m.cursor = (m.cursor + 1) % len(sections)
		case "shift+tab":
			m.cursor = (m.cursor + len(sections) - 1) % len(sections)
		case "home":
			m.cursor = 0
		case "end":
			m.cursor = len(sections) - 1
		case "enter":
			m.selected = m.cursor
			if m.selected == 1 {
				m.dockerBusy, m.dockerErr, m.dockerOutput = true, "", ""
				return m, m.dockerCommand()
			}
		case "esc":
			if m.dockerOutput != "" {
				m.dockerOutput = ""
				m.dockerAction = ""
				return m, nil
			}
			m.selected, m.cursor = 0, 0
		case "r":
			if m.selected == 1 {
				m.dockerBusy, m.dockerErr, m.dockerOutput = true, "", ""
				return m, m.dockerCommand()
			}
		case "1", "2", "3", "4", "5", "6":
			m.cursor = int(key[0] - '1')
			m.selected = m.cursor
			if m.selected == 1 {
				m.dockerBusy, m.dockerErr, m.dockerOutput = true, "", ""
				return m, m.dockerCommand()
			}
		}
	}
	return m, nil
}

func (m Model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	return v
}
