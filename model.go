package main

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type SessionType int

const (
	WorkSession SessionType = iota
	ShortBreak
	LongBreak
)

type model struct {
	config           Config
	sessionType      SessionType
	timeRemaining    time.Duration
	totalTime        time.Duration
	running          bool
	sessionCount     int
	animationFrame   int
	quitting         bool
}

type tickMsg time.Time

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func initialModel(config Config) model {
	workDuration := time.Duration(config.WorkDuration) * time.Minute
	return model{
		config:         config,
		sessionType:    WorkSession,
		timeRemaining:  workDuration,
		totalTime:      workDuration,
		running:        false,
		sessionCount:   0,
		animationFrame: 0,
		quitting:       false,
	}
}

func (m model) Init() tea.Cmd {
	return tickCmd()
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit
		case " ", "p":
			m.running = !m.running
		case "r":
			m = m.reset()
		case "s":
			m = m.skipSession()
		}

	case tickMsg:
		m.animationFrame = (m.animationFrame + 1) % 8

		if m.running && m.timeRemaining > 0 {
			m.timeRemaining -= time.Second

			if m.timeRemaining <= 0 {
				m = m.nextSession()
			}
		}
		return m, tickCmd()
	}

	return m, nil
}

func (m model) reset() model {
	switch m.sessionType {
	case WorkSession:
		m.totalTime = time.Duration(m.config.WorkDuration) * time.Minute
	case ShortBreak:
		m.totalTime = time.Duration(m.config.BreakDuration) * time.Minute
	case LongBreak:
		m.totalTime = time.Duration(m.config.LongBreakDuration) * time.Minute
	}
	m.timeRemaining = m.totalTime
	m.running = false
	return m
}

func (m model) skipSession() model {
	m = m.nextSession()
	m.running = false
	return m
}

func (m model) nextSession() model {
	if m.sessionType == WorkSession {
		m.sessionCount++
		if m.sessionCount%m.config.SessionsUntilLongBreak == 0 {
			m.sessionType = LongBreak
			m.totalTime = time.Duration(m.config.LongBreakDuration) * time.Minute
		} else {
			m.sessionType = ShortBreak
			m.totalTime = time.Duration(m.config.BreakDuration) * time.Minute
		}
	} else {
		m.sessionType = WorkSession
		m.totalTime = time.Duration(m.config.WorkDuration) * time.Minute
	}
	m.timeRemaining = m.totalTime
	m.running = false
	return m
}

func (m model) View() string {
	if m.quitting {
		return ""
	}

	var s string

	// Title with animation
	title := m.renderTitle()
	s += title + "\n\n"

	// Timer display
	timer := m.renderTimer()
	s += timer + "\n\n"

	// Message
	message := m.renderMessage()
	s += message + "\n\n"

	// Progress bar
	progressBar := m.renderProgressBar()
	s += progressBar + "\n\n"

	// Session info
	sessionInfo := m.renderSessionInfo()
	s += sessionInfo + "\n\n"

	// Controls
	controls := m.renderControls()
	s += controls

	return containerStyle.Render(s)
}

func (m model) renderTitle() string {
	var title string
	var emoji string

	switch m.sessionType {
	case WorkSession:
		title = "WORK TIME"
		emoji = workEmojis[m.animationFrame%len(workEmojis)]
	case ShortBreak:
		title = "SHORT BREAK"
		emoji = breakEmojis[m.animationFrame%len(breakEmojis)]
	case LongBreak:
		title = "LONG BREAK"
		emoji = breakEmojis[m.animationFrame%len(breakEmojis)]
	}

	titleText := titleStyle.Render(fmt.Sprintf("%s  %s", emoji, title))
	return lipgloss.NewStyle().Width(60).Align(lipgloss.Center).Render(titleText)
}

func (m model) renderTimer() string {
	minutes := int(m.timeRemaining.Minutes())
	seconds := int(m.timeRemaining.Seconds()) % 60

	timeStr := fmt.Sprintf("%02d:%02d", minutes, seconds)

	var style lipgloss.Style
	if m.running {
		if m.sessionType == WorkSession {
			style = timerActiveStyle
		} else {
			style = timerBreakStyle
		}
	} else {
		style = timerPausedStyle
	}

	timerText := style.Render(timeStr)
	return lipgloss.NewStyle().Width(60).Align(lipgloss.Center).Render(timerText)
}

func (m model) renderMessage() string {
	var message string

	if m.sessionType == WorkSession {
		message = m.config.WorkMessage
	} else {
		message = m.config.BreakMessage
	}

	messageText := messageStyle.Render(message)
	return lipgloss.NewStyle().Width(60).Align(lipgloss.Center).Render(messageText)
}

func (m model) renderProgressBar() string {
	percent := float64(m.totalTime-m.timeRemaining) / float64(m.totalTime)
	width := 50
	filled := int(percent * float64(width))

	bar := ""
	for i := 0; i < width; i++ {
		if i < filled {
			bar += "█"
		} else {
			bar += "░"
		}
	}

	var style lipgloss.Style
	if m.sessionType == WorkSession {
		style = progressBarWorkStyle
	} else {
		style = progressBarBreakStyle
	}

	barText := style.Render(bar)
	return lipgloss.NewStyle().Width(60).Align(lipgloss.Center).Render(barText)
}

func (m model) renderSessionInfo() string {
	status := "Paused"
	if m.running {
		status = "Running"
	}

	info := fmt.Sprintf("Session %d | Status: %s", m.sessionCount+1, status)
	infoText := sessionInfoStyle.Render(info)
	return lipgloss.NewStyle().Width(60).Align(lipgloss.Center).Render(infoText)
}

func (m model) renderControls() string {
	controls := "space: start/pause | r: reset | s: skip | q: quit"
	controlsText := controlsStyle.Render(controls)
	return lipgloss.NewStyle().Width(60).Align(lipgloss.Center).Render(controlsText)
}

var workEmojis = []string{"💼", "⚡", "🔥", "💪", "🎯", "🚀", "⭐", "✨"}
var breakEmojis = []string{"☕", "🌸", "🎨", "🌈", "🎵", "🌺", "🦋", "🌟"}

var (
	titleStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FF6B6B")).
		PaddingTop(1).
		PaddingBottom(1)

	timerActiveStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#4ECDC4")).
		Background(lipgloss.Color("#1A535C")).
		Padding(2, 4).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#4ECDC4"))

	timerBreakStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#95E1D3")).
		Background(lipgloss.Color("#38817A")).
		Padding(2, 4).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#95E1D3"))

	timerPausedStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#95A5A6")).
		Background(lipgloss.Color("#34495E")).
		Padding(2, 4).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#95A5A6"))

	progressBarWorkStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FF6B6B"))

	progressBarBreakStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#95E1D3"))

	sessionInfoStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#F4E4C1")).
		Italic(true)

	messageStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFE66D")).
		Bold(true).
		Padding(0, 2)

	controlsStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#7F8C8D")).
		Faint(true)

	containerStyle = lipgloss.NewStyle().
		Padding(2, 4).
		BorderStyle(lipgloss.DoubleBorder()).
		BorderForeground(lipgloss.Color("#FFE66D"))
)
