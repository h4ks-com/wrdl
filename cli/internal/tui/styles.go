package tui

import (
	"github.com/charmbracelet/lipgloss"
)

var (
	// Colors
	primaryColor    = lipgloss.Color("#667eea")
	secondaryColor  = lipgloss.Color("#764ba2")
	successColor    = lipgloss.Color("#48bb78")
	errorColor      = lipgloss.Color("#e53e3e")
	warningColor    = lipgloss.Color("#ed8936")
	mutedColor      = lipgloss.Color("#718096")
	backgroundColor = lipgloss.Color("#f7fafc")

	// Base styles
	titleStyle = lipgloss.NewStyle().
			Foreground(primaryColor).
			Bold(true).
			Padding(1, 2)

	subtitleStyle = lipgloss.NewStyle().
			Foreground(mutedColor).
			Italic(true)

	headerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#ffffff")).
			Background(primaryColor).
			Padding(0, 2).
			Bold(true)

	// Card styles
	cardStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(primaryColor).
			Padding(1, 2).
			Margin(1, 0)

	selectedCardStyle = cardStyle.Copy().
				BorderForeground(successColor).
				Background(lipgloss.Color("#f0fff4"))

	// Button styles
	buttonStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#ffffff")).
			Background(primaryColor).
			Padding(0, 2).
			Margin(0, 1).
			Bold(true)

	selectedButtonStyle = buttonStyle.Copy().
				Background(successColor)

	// Input styles
	inputStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(mutedColor).
			Padding(0, 1)

	focusedInputStyle = inputStyle.Copy().
				BorderForeground(primaryColor)

	// Message styles
	errorStyle = lipgloss.NewStyle().
			Foreground(errorColor).
			Bold(true)

	successStyle = lipgloss.NewStyle().
			Foreground(successColor).
			Bold(true)

	warningStyle = lipgloss.NewStyle().
			Foreground(warningColor).
			Bold(true)

	infoStyle = lipgloss.NewStyle().
			Foreground(primaryColor)

	// List styles
	listStyle = lipgloss.NewStyle().
			Padding(0, 2)

	listItemStyle = lipgloss.NewStyle().
			Padding(0, 1)

	selectedListItemStyle = listItemStyle.Copy().
				Foreground(successColor).
				Bold(true)

	// Help styles
	helpStyle = lipgloss.NewStyle().
			Foreground(mutedColor).
			Margin(1, 0)
)

func renderTitle(title string) string {
	return titleStyle.Render(title)
}

func renderHeader(text string) string {
	return headerStyle.Render(text)
}

func renderCard(content string, selected bool) string {
	if selected {
		return selectedCardStyle.Render(content)
	}
	return cardStyle.Render(content)
}

func renderButton(text string, selected bool) string {
	if selected {
		return selectedButtonStyle.Render(text)
	}
	return buttonStyle.Render(text)
}

func renderError(text string) string {
	return errorStyle.Render("❌ " + text)
}

func renderSuccess(text string) string {
	return successStyle.Render("✅ " + text)
}

func renderWarning(text string) string {
	return warningStyle.Render("⚠️  " + text)
}

func renderInfo(text string) string {
	return infoStyle.Render("ℹ️  " + text)
}
