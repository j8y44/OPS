package tui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

var (
	accent = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	muted  = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	active = lipgloss.NewStyle().Bold(true).Reverse(true)
)

func fit(content string, width, height int) string {
	if width <= 0 || height <= 0 { return "" }
	lines := strings.Split(content, "\n")
	if len(lines) > height { lines = lines[:height] }
	for i, line := range lines {
		line = ansi.Truncate(line, width, "")
		lines[i] = line + strings.Repeat(" ", max(0, width-ansi.StringWidth(line)))
	}
	for len(lines) < height { lines = append(lines, strings.Repeat(" ", width)) }
	return strings.Join(lines, "\n")
}

func panel(title, content string, width, height int) string {
	inner := fit(accent.Render(title)+"\n\n"+content, width-4, height-2)
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("60")).Padding(0, 1).Render(inner)
}

func (m Model) render() string {
	w, h := m.width, m.height
	if w <= 0 || h <= 0 { return "" }
	if w < 40 || h < 16 {
		return fit("OPSPILOT\nResize to at least 40 x 16.\nQ / Ctrl+C quit", w, h)
	}
	header := accent.Render("OPS") + " / OPSPILOT" + muted.Render("    DEVOPS CONTROL CENTER")
	status := muted.Render("LOCAL WORKSPACE  /  CONTAINER MONITORING")
	if w < 64 { status = muted.Render("LOCAL DEVOPS / CONTAINERS") }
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
	footer := "Arrows/Tab move  Enter open  1-6 jump  R refresh  ? help  Q quit"
	if w < 64 { footer = "Tab/Enter | R refresh | ? help | Q quit" }
	if m.selected == 1 && m.dockerLoaded && m.dockerOutput == "" {
		footer = "J/K select | I inspect | G logs | R refresh | Esc back"
	}
	if m.dockerOutput != "" { footer = "Esc back to containers | Q quit" }
	if m.help { footer = "? / Esc close help | Q quit" }
	return fit(header+"\n"+status+"\n"+body+"\n"+muted.Render(footer)+"\n"+
		muted.Render("OpsPilot"), w, h)
}

func (m Model) sidebar(width, height int) string {
	rows := []string{}
	for i, name := range sections {
		marker, cursor := " ", " "
		if i == m.selected { marker = "*" }
		if i == m.cursor { cursor = ">" }
		row := fmt.Sprintf("%s%s %d %s", cursor, marker, i+1, name)
		if i == m.cursor { row = active.Render(fit(row, width-4, 1)) }
		rows = append(rows, row, "")
	}
	rows = append(rows, muted.Render("* Open section"), muted.Render("> Cursor"))
	return panel("WORKSPACE", strings.Join(rows, "\n"), width, height)
}

func (m Model) content(width, height int) string {
	if m.selected == 0 { return overview(width, height) }
	if m.selected == 1 { return m.dockerContent(width, height) }
	return panel(strings.ToUpper(sections[m.selected]), moduleContent(m.selected, width-4), width, height)
}

func (m Model) dockerContent(width, height int) string {
	if m.dockerOutput != "" {
		title := "CONTAINER INSPECTION"
		if m.dockerAction == "logs" { title = "CONTAINER LOGS / LAST 100 LINES" }
		return panel(title, ansi.Wrap(m.dockerOutput, width-4, ""), width, height)
	}
	var body string
	switch {
	case m.dockerBusy:
		body = "CONTACTING DOCKER...\n\nRetrieving container information."
	case m.dockerErr != "":
		body = "DOCKER UNAVAILABLE\n\n" + m.dockerErr + "\n\nStart Docker Desktop, then press R to retry.\nNo containers were changed."
	case !m.dockerLoaded:
		body = "DOCKER NOT CONNECTED\n\nOpen this section to query the local Docker daemon.\nAll Docker operations are read-only."
	default:
		body = fmt.Sprintf("CONNECTED  /  SERVER %s\nCONTAINERS FOUND: %d\n\n", m.dockerData.ServerVersion, len(m.dockerData.Containers))
		if len(m.dockerData.Containers) == 0 { body += "No containers found.\n" }
		for i, c := range m.dockerData.Containers {
			prefix := "  "
			if i == m.dockerCursor { prefix = "> " }
			body += fmt.Sprintf("%s%s  %s\n  %s\n  %s\n", prefix, c.Name, c.Status, c.Image, c.Ports)
		}
		body += "\nJ/K select  |  I inspect  |  G logs  |  R refresh"
	}
	return panel("DOCKER / CONTAINERS", ansi.Wrap(body, width-4, ""), width, height)
}

func overview(width, height int) string {
	intro := accent.Render("WORKSPACE OVERVIEW") + "\n" + muted.Render("A local-first DevOps workspace.")
	cards := []struct{ title, detail string }{
		{"DOCKER", "Container discovery and logs"},
		{"PIPELINES", "GitHub Actions"},
		{"KUBERNETES", "Cluster operations"},
	}
	var rendered []string
	if width >= 75 {
		cardWidth := (width - 2) / 3
		for _, card := range cards { rendered = append(rendered, panel(card.title, card.detail, cardWidth, 6)) }
		intro += "\n\n" + lipgloss.JoinHorizontal(lipgloss.Top, rendered[0], " ", rendered[1], " ", rendered[2])
	} else {
		for _, card := range cards { intro += "\n\n" + card.title + " / " + card.detail }
	}
	if height >= 19 {
		intro += "\n\n" + accent.Render("DOCKER SAFETY") + "\n" +
			"Container discovery, inspection and log viewing use read-only Docker commands.\n" +
			muted.Render("OpsPilot does not start, stop, remove or modify containers.")
	}
	return fit(intro, width, height)
}

func moduleContent(section, width int) string {
	var body string
	switch section {
	case 2: body = "GITHUB ACTIONS\n\nPipeline integration is not configured."
	case 3: body = "KUBERNETES\n\nCluster integration is not configured."
	case 4: body = "SECURITY\n\nSecurity diagnostics are not configured."
	case 5: body = "WORKSPACE INFORMATION\n\nMode: local-first\nDocker: read-only discovery, inspection and logs\nCredentials: none required for Docker"
	}
	return ansi.Wrap(body, width, "")
}

func helpContent() string {
	return "Arrows / h j k l  Move workspace cursor\nTab / Shift+Tab   Cycle sections\nHome / End       First / last section\nEnter            Open highlighted section\n1-6              Open section directly\nJ / K            Select Docker container\nI                Inspect selected container\nG                View last 100 log lines\nR                Refresh Docker containers\nEsc              Close details / return\n?                Toggle this help\nQ / Ctrl+C       Quit\n\nDocker commands are read-only."
}
