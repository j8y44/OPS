package tui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

var (
	accent  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	muted   = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	active  = lipgloss.NewStyle().Bold(true).Reverse(true)
	planned = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
)

func fit(content string, width, height int) string {
	if width <= 0 || height <= 0 {
		return ""
	}
	lines := strings.Split(content, "\n")
	if len(lines) > height {
		lines = lines[:height]
	}
	for i, line := range lines {
		line = ansi.Truncate(line, width, "")
		lines[i] = line + strings.Repeat(" ", max(0, width-ansi.StringWidth(line)))
	}
	for len(lines) < height {
		lines = append(lines, strings.Repeat(" ", width))
	}
	return strings.Join(lines, "\n")
}

func panel(title, content string, width, height int) string {
	inner := fit(accent.Render(title)+"\n\n"+content, width-4, height-2)
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("60")).Padding(0, 1).Render(inner)
}

func (m Model) render() string {
	w, h := m.width, m.height
	if w <= 0 || h <= 0 {
		return ""
	}
	if w < 40 || h < 16 {
		return fit("OPSPILOT\nResize to at least 40 x 16.\nQ / Ctrl+C quit", w, h)
	}
	header := accent.Render("OPS") + " / OPSPILOT" + muted.Render("    DEVOPS CONTROL CENTER")
	status := muted.Render("LOCAL WORKSPACE  /  DOCKER READ-ONLY DISCOVERY")
	if w < 64 {
		status = muted.Render("DOCKER DISCOVERY / READ-ONLY")
	}
	bodyHeight := h - 4
	var body string
	if m.help {
		body = panel("KEYBOARD HELP", helpContent(), w, bodyHeight)
	} else if w >= 88 && h >= 24 {
		body = lipgloss.JoinHorizontal(lipgloss.Top, m.sidebar(24, bodyHeight), " ", m.content(w-25, bodyHeight))
	} else {
		nav := fmt.Sprintf("%d/%d > %s  |  Enter open", m.cursor+1, len(sections), sections[m.cursor])
		body = active.Render(fit(nav, w, 1)) + "\n" + m.content(w, bodyHeight-1)
	}
	footer := "Arrows/Tab move  Enter open  1-6 jump  R refresh Docker  ? help  Q quit"
	if w < 64 {
		footer = "Tab/Enter | R refresh | ? help | Q quit"
	}
	if m.help {
		footer = "? / Esc close help | Q quit"
	}
	return fit(header+"\n"+status+"\n"+body+"\n"+muted.Render(footer)+"\n"+
		muted.Render("OpsPilot / Day 3"), w, h)
}

func (m Model) sidebar(width, height int) string {
	rows := []string{}
	for i, name := range sections {
		marker, cursor := " ", " "
		if i == m.selected {
			marker = "*"
		}
		if i == m.cursor {
			cursor = ">"
		}
		row := fmt.Sprintf("%s%s %d %s", cursor, marker, i+1, name)
		if i == m.cursor {
			row = active.Render(fit(row, width-4, 1))
		}
		rows = append(rows, row, "")
	}
	rows = append(rows, muted.Render("* Open section"), muted.Render("> Cursor"))
	return panel("WORKSPACE", strings.Join(rows, "\n"), width, height)
}

func (m Model) content(width, height int) string {
	if m.selected == 0 {
		return overview(width, height)
	}
	if m.selected == 1 {
		return m.dockerContent(width, height)
	}
	return panel(strings.ToUpper(sections[m.selected]), moduleContent(m.selected, width-4), width, height)
}

func (m Model) dockerContent(width, height int) string {
	var body string
	switch {
	case m.dockerBusy:
		body = "CONNECTING TO DOCKER...\n\nQuerying the local Docker daemon."
	case m.dockerErr != "":
		body = "DOCKER UNAVAILABLE\n\n" + m.dockerErr + "\n\nStart Docker Desktop, then press R to retry.\nNo containers were changed."
	case !m.dockerLoaded:
		body = "DOCKER READY TO CHECK\n\nOpen this section to query the local Docker daemon.\nOnly read-only commands are used."
	default:
		body = fmt.Sprintf("CONNECTED  /  SERVER %s\nCONTAINERS FOUND: %d\n\n", m.dockerData.ServerVersion, len(m.dockerData.Containers))
		if len(m.dockerData.Containers) == 0 {
			body += "No containers found.\n"
		}
		for _, c := range m.dockerData.Containers {
			body += fmt.Sprintf("%s  %s\n%s\n%s\n", c.Name, c.Status, c.Image, c.Ports)
		}
		body += "\nPress R to refresh. All queries are read-only."
	}
	return panel("DOCKER / CONTAINERS", ansi.Wrap(body, width-4, ""), width, height)
}

func overview(width, height int) string {
	intro := accent.Render("WORKSPACE OVERVIEW") + "\n" + muted.Render("Your local-first DevOps workspace.")
	cards := []struct{ title, detail string }{{"DOCKER", "LIVE / Day 3"}, {"PIPELINES", "PLANNED / Day 5"}, {"DIAGNOSTICS", "PLANNED / Day 6"}}
	var rendered []string
	if width >= 75 {
		cardWidth := (width - 2) / 3
		for _, card := range cards {
			rendered = append(rendered, panel(card.title, card.detail, cardWidth, 6))
		}
		intro += "\n\n" + lipgloss.JoinHorizontal(lipgloss.Top, rendered[0], " ", rendered[1], " ", rendered[2])
	} else {
		for _, card := range cards {
			intro += "\n\n" + card.title + " / " + card.detail
		}
	}
	if height >= 19 {
		intro += "\n\n" + accent.Render("NEXT UP") + "\n" +
			"Open Docker to discover local containers. Press R to refresh.\n\n" +
			muted.Render("Docker queries are read-only; no containers are started, stopped or removed.")
	}
	return fit(intro, width, height)
}

func moduleContent(section, width int) string {
	var body string
	switch section {
	case 2:
		body = "PLANNED / DAY 5\n\nGitHub Actions workflow monitoring arrives on Day 5."
	case 3:
		body = "FUTURE MODULE\n\nKubernetes monitoring is outside the current 8-day sprint."
	case 4:
		body = "PLANNED / DAY 6-7\n\nDiagnostics, JSON output and security hardening."
	case 5:
		body = "WORKSPACE INFORMATION\n\nMode: local-first\nDocker: read-only discovery\nCredentials: none required"
	}
	return ansi.Wrap(body, width, "")
}

func helpContent() string {
	return "Arrows / h j k l  Move cursor\nTab / Shift+Tab   Cycle sections\nHome / End       First / last section\nEnter            Open highlighted section\n1-6              Open section directly\nR                Refresh Docker containers\nEsc              Return to Overview\n?                Toggle this help\nQ / Ctrl+C       Quit\n\nDocker uses read-only local CLI queries."
}
