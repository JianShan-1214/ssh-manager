package tui

import (
	"github.com/charmbracelet/lipgloss"
)

var (
	// Color definitions
	primaryColor   = lipgloss.Color("#7C3AED") // Purple
	secondaryColor = lipgloss.Color("#6B7280") // Gray
	successColor   = lipgloss.Color("#10B981") // Green
	errorColor     = lipgloss.Color("#EF4444") // Red
	warningColor   = lipgloss.Color("#F59E0B") // Yellow
	
	// Base styles
	baseStyle = lipgloss.NewStyle().
		Padding(1, 2)
	
	// Header styles
	headerStyle = lipgloss.NewStyle().
		Foreground(primaryColor).
		Bold(true).
		Padding(0, 1).
		MarginBottom(1)
	
	// Server list item styles
	serverItemStyle = lipgloss.NewStyle().
		Padding(0, 2).
		MarginBottom(0)
	
	selectedServerItemStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFFFFF")).
		Background(primaryColor).
		Padding(0, 2).
		MarginBottom(0).
		Bold(true)
	
	// Server info styles
	serverNameStyle = lipgloss.NewStyle().
		Bold(true)
	
	serverInfoStyle = lipgloss.NewStyle().
		Foreground(secondaryColor).
		Italic(true)
	
	// Authentication method styles
	authKeyStyle = lipgloss.NewStyle().
		Foreground(successColor)
	
	authPasswordStyle = lipgloss.NewStyle().
		Foreground(warningColor)
	
	authUnknownStyle = lipgloss.NewStyle().
		Foreground(errorColor)
	
	// Footer styles
	footerStyle = lipgloss.NewStyle().
		Foreground(secondaryColor).
		BorderTop(true).
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(secondaryColor).
		Padding(1, 2).
		MarginTop(1)
	
	// Message styles
	messageStyle = lipgloss.NewStyle().
		Foreground(successColor).
		Padding(0, 2).
		MarginTop(1)
	
	errorMessageStyle = lipgloss.NewStyle().
		Foreground(errorColor).
		Padding(0, 2).
		MarginTop(1)
	
	// Search styles
	searchBoxStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(primaryColor).
		Padding(0, 1).
		MarginBottom(1)
	
	searchPromptStyle = lipgloss.NewStyle().
		Foreground(primaryColor).
		Bold(true)
	
	searchHighlightStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFFFFF")).
		Background(warningColor).
		Bold(true)
	
	// Container styles
	containerStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(secondaryColor).
		Padding(1)
	
	// Empty state style
	emptyStateStyle = lipgloss.NewStyle().
		Foreground(secondaryColor).
		Italic(true).
		Align(lipgloss.Center).
		Padding(2)
	
	// Form styles
	labelStyle = lipgloss.NewStyle().
		Foreground(secondaryColor).
		Bold(false)
	
	focusedLabelStyle = lipgloss.NewStyle().
		Foreground(primaryColor).
		Bold(true)
	
	fieldDescriptionStyle = lipgloss.NewStyle().
		Foreground(secondaryColor).
		Italic(true).
		Faint(true)
	
	// Enhanced status styles
	validationSuccessStyle = lipgloss.NewStyle().
		Foreground(successColor).
		Bold(true)
	
	validationErrorStyle = lipgloss.NewStyle().
		Foreground(errorColor).
		Bold(true)
	
	validationWarningStyle = lipgloss.NewStyle().
		Foreground(warningColor).
		Bold(true)
	
	// Progress and status styles
	progressStyle = lipgloss.NewStyle().
		Foreground(primaryColor).
		Italic(true)
	
	statusInfoStyle = lipgloss.NewStyle().
		Foreground(secondaryColor).
		Faint(true)
	
	// Help section styles
	helpSectionStyle = lipgloss.NewStyle().
		Foreground(primaryColor).
		Bold(true).
		Underline(true)
	
	helpItemStyle = lipgloss.NewStyle().
		Foreground(secondaryColor).
		PaddingLeft(2)
)

// ApplyWidth applies width constraints to styles
func ApplyWidth(width int) {
	containerWidth := width - 4 // Account for padding and borders
	
	baseStyle = baseStyle.Width(containerWidth)
	containerStyle = containerStyle.Width(containerWidth)
	footerStyle = footerStyle.Width(containerWidth - 4)
	searchBoxStyle = searchBoxStyle.Width(containerWidth - 2)
}