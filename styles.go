package main

import "github.com/charmbracelet/lipgloss"

var (
	// Colors
	colBG      = lipgloss.Color("#0d1117")
	colSurface = lipgloss.Color("#161b22")
	colBorder  = lipgloss.Color("#30363d")
	colText    = lipgloss.Color("#c9d1d9")
	colMuted   = lipgloss.Color("#8b949e")
	colGold    = lipgloss.Color("#ffd700")
	colBlue    = lipgloss.Color("#58a6ff")
	colGreen   = lipgloss.Color("#3fb950")
	colRed     = lipgloss.Color("#f85149")
	colOrange  = lipgloss.Color("#d29922")
	colPurple  = lipgloss.Color("#bc8cff")

	// Base
	base = lipgloss.NewStyle().Foreground(colText)

	// Title / header
	titleStyle = lipgloss.NewStyle().
			Foreground(colGold).
			Bold(true).
			Align(lipgloss.Center)

	subtitleStyle = lipgloss.NewStyle().
			Foreground(colBlue).
			Bold(true).
			Align(lipgloss.Center)

	mutedStyle = lipgloss.NewStyle().
			Foreground(colMuted).
			Align(lipgloss.Center)

	// Menu box
	menuBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colBorder).
			Background(colSurface).
			Padding(1, 3)

	// Menu items
	menuItemStyle = lipgloss.NewStyle().
			Foreground(colText).
			PaddingLeft(2)

	menuItemActiveStyle = lipgloss.NewStyle().
				Foreground(colGold).
				Bold(true).
				PaddingLeft(0)

	menuItemArrow = lipgloss.NewStyle().Foreground(colGold).Bold(true)

	// Quiz / question
	questionBoxStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colBlue).
				Background(colSurface).
				Padding(1, 2).
				Align(lipgloss.Left)

	questionTextStyle = lipgloss.NewStyle().
				Foreground(colText).
				Bold(true)

	// Answer options
	optionStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colBorder).
			Foreground(colText).
			Padding(0, 2).
			MarginBottom(1)

	optionSelectedStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colBlue).
				Foreground(colBlue).
				Bold(true).
				Padding(0, 2).
				MarginBottom(1)

	optionCorrectStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colGreen).
				Foreground(colGreen).
				Bold(true).
				Padding(0, 2).
				MarginBottom(1)

	optionWrongStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colRed).
				Foreground(colRed).
				Padding(0, 2).
				MarginBottom(1)

	// Feedback / explanation
	correctBannerStyle = lipgloss.NewStyle().
				Foreground(colGreen).
				Bold(true).
				Align(lipgloss.Center)

	wrongBannerStyle = lipgloss.NewStyle().
				Foreground(colRed).
				Bold(true).
				Align(lipgloss.Center)

	explanationBoxStyle = lipgloss.NewStyle().
				Border(lipgloss.NormalBorder()).
				BorderForeground(colBorder).
				Foreground(colMuted).
				Padding(0, 2)

	// Progress
	progressLabelStyle = lipgloss.NewStyle().Foreground(colMuted)

	// Timer
	timerOkStyle  = lipgloss.NewStyle().Foreground(colGreen).Bold(true)
	timerWarnStyle = lipgloss.NewStyle().Foreground(colOrange).Bold(true)
	timerUrgStyle  = lipgloss.NewStyle().Foreground(colRed).Bold(true)

	// Stats
	statHeaderStyle = lipgloss.NewStyle().
			Foreground(colGold).
			Bold(true).
			Underline(true)

	statRowStyle    = lipgloss.NewStyle().Foreground(colText)
	statMutedStyle  = lipgloss.NewStyle().Foreground(colMuted)

	// Results
	scoreBigStyle = lipgloss.NewStyle().
			Foreground(colGold).
			Bold(true).
			Align(lipgloss.Center)

	// Category pill
	catPillStyle = lipgloss.NewStyle().
			Foreground(colPurple).
			Bold(true)

	// Hint bar
	hintStyle = lipgloss.NewStyle().
			Foreground(colMuted).
			Align(lipgloss.Center)
)

func pct(correct, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(correct) / float64(total) * 100
}

func gradeColor(p float64) lipgloss.Style {
	switch {
	case p >= 90:
		return lipgloss.NewStyle().Foreground(colGreen).Bold(true)
	case p >= 70:
		return lipgloss.NewStyle().Foreground(colBlue).Bold(true)
	case p >= 50:
		return lipgloss.NewStyle().Foreground(colOrange).Bold(true)
	default:
		return lipgloss.NewStyle().Foreground(colRed).Bold(true)
	}
}

func progressBar(done, total, width int) string {
	if total == 0 || width <= 0 {
		return ""
	}
	filled := done * width / total
	if filled > width {
		filled = width
	}
	bar := ""
	for i := 0; i < width; i++ {
		if i < filled {
			bar += lipgloss.NewStyle().Foreground(colBlue).Render("█")
		} else {
			bar += lipgloss.NewStyle().Foreground(colBorder).Render("░")
		}
	}
	return bar
}
