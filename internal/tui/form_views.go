package tui

import (
	"fmt"
	"strings"
)

// renderAddViewWithPasswordOption renders the add server form view with password storage option
func (m Model) renderAddViewWithPasswordOption() string {
	// Apply width constraints
	if m.width > 0 {
		ApplyWidth(m.width)
	}
	
	var content strings.Builder
	
	// Header
	header := headerStyle.Render("Add New Server")
	content.WriteString(header + "\n\n")
	
	// Form description
	description := labelStyle.Render("Fill in the server details below. Provide either Key Path or Password for authentication.")
	content.WriteString(description + "\n\n")
	
	// Form fields
	fieldLabels := []string{
		"Name:",
		"Host:",
		"Port:",
		"User:",
		"Key Path:",
		"Password:",
		"Save Password:",
	}
	
	fieldDescriptions := []string{
		"Unique name to identify this server",
		"Hostname or IP address of the server",
		"SSH port (default: 22)",
		"Username for SSH connection",
		"Path to SSH private key (optional - leave empty for password auth)",
		"Password for SSH connection (optional - leave empty for key auth)",
		"Save password securely (encrypted storage) - Space to toggle",
	}
	
	for i, label := range fieldLabels {
		// Field label
		labelText := fmt.Sprintf("%-13s", label)
		if i == m.focusedInput {
			labelText = focusedLabelStyle.Render(labelText)
		} else {
			labelText = labelStyle.Render(labelText)
		}
		
		var fieldLine string
		
		// Handle special case for "Save Password" checkbox
		if i == 6 { // Save Password field
			var checkboxText string
			if m.savePassword {
				checkboxText = "[✓] Save password securely"
			} else {
				checkboxText = "[ ] Save password securely"
			}
			
			if i == m.focusedInput {
				checkboxText = focusedLabelStyle.Render(checkboxText)
			} else {
				checkboxText = labelStyle.Render(checkboxText)
			}
			
			fieldLine = labelText + " " + checkboxText
		} else if i < len(m.inputs) {
			// Regular input field
			inputField := m.inputs[i].View()
			fieldLine = labelText + " " + inputField
		}
		
		content.WriteString(fieldLine + "\n")
		
		// Add field description for focused field
		if i == m.focusedInput {
			descText := fieldDescriptionStyle.Render("  " + fieldDescriptions[i])
			content.WriteString(descText + "\n")
		}
		
		// Add spacing between fields
		if i < len(fieldLabels)-1 {
			content.WriteString("\n")
		}
	}
	
	// Messages
	content.WriteString("\n")
	if m.message != "" {
		content.WriteString(messageStyle.Render(m.message) + "\n")
	}
	if m.err != nil {
		content.WriteString(errorMessageStyle.Render("Error: "+m.err.Error()) + "\n")
	}
	
	// Footer with help
	footer := m.renderAddFooterWithPasswordOption()
	content.WriteString("\n" + footer)
	
	return containerStyle.Render(content.String())
}

// renderEditViewWithPasswordOption renders the edit server form view with password storage option
func (m Model) renderEditViewWithPasswordOption() string {
	// Apply width constraints
	if m.width > 0 {
		ApplyWidth(m.width)
	}
	
	var content strings.Builder
	
	// Header
	header := headerStyle.Render(fmt.Sprintf("Edit Server: %s", m.editingServerName))
	content.WriteString(header + "\n\n")
	
	// Form description
	description := labelStyle.Render("Modify the server details below. Provide either Key Path or Password for authentication.")
	content.WriteString(description + "\n\n")
	
	// Form fields
	fieldLabels := []string{
		"Name:",
		"Host:",
		"Port:",
		"User:",
		"Key Path:",
		"Password:",
		"Save Password:",
	}
	
	fieldDescriptions := []string{
		"Unique name to identify this server",
		"Hostname or IP address of the server",
		"SSH port (default: 22)",
		"Username for SSH connection",
		"Path to SSH private key (optional - leave empty for password auth)",
		"Password for SSH connection (optional - leave empty for key auth)",
		"Save password securely (encrypted storage) - Space to toggle",
	}
	
	for i, label := range fieldLabels {
		// Field label
		labelText := fmt.Sprintf("%-13s", label)
		if i == m.focusedInput {
			labelText = focusedLabelStyle.Render(labelText)
		} else {
			labelText = labelStyle.Render(labelText)
		}
		
		var fieldLine string
		
		// Handle special case for "Save Password" checkbox
		if i == 6 { // Save Password field
			var checkboxText string
			if m.savePassword {
				checkboxText = "[✓] Save password securely"
			} else {
				checkboxText = "[ ] Save password securely"
			}
			
			if i == m.focusedInput {
				checkboxText = focusedLabelStyle.Render(checkboxText)
			} else {
				checkboxText = labelStyle.Render(checkboxText)
			}
			
			fieldLine = labelText + " " + checkboxText
		} else if i < len(m.inputs) {
			// Regular input field
			inputField := m.inputs[i].View()
			fieldLine = labelText + " " + inputField
		}
		
		content.WriteString(fieldLine + "\n")
		
		// Add field description for focused field
		if i == m.focusedInput {
			descText := fieldDescriptionStyle.Render("  " + fieldDescriptions[i])
			content.WriteString(descText + "\n")
		}
		
		// Add spacing between fields
		if i < len(fieldLabels)-1 {
			content.WriteString("\n")
		}
	}
	
	// Messages
	content.WriteString("\n")
	if m.message != "" {
		content.WriteString(messageStyle.Render(m.message) + "\n")
	}
	if m.err != nil {
		content.WriteString(errorMessageStyle.Render("Error: "+m.err.Error()) + "\n")
	}
	
	// Footer with help
	footer := m.renderEditFooterWithPasswordOption()
	content.WriteString("\n" + footer)
	
	return containerStyle.Render(content.String())
}

// renderAddFooterWithPasswordOption renders the help footer for add mode with password options
func (m Model) renderAddFooterWithPasswordOption() string {
	helpItems := []string{
		"Tab/↑↓: navigate fields",
		"Space: toggle checkbox",
		"Enter/Ctrl+S: save server",
		"Ctrl+R: clear form",
		"Esc: cancel",
	}
	
	helpText := strings.Join(helpItems, " • ")
	return footerStyle.Render(helpText)
}

// renderEditFooterWithPasswordOption renders the help footer for edit mode with password options
func (m Model) renderEditFooterWithPasswordOption() string {
	helpItems := []string{
		"Tab/↑↓: navigate fields",
		"Space: toggle checkbox",
		"Enter/Ctrl+S: update server",
		"Ctrl+R: reset form",
		"Esc: cancel",
	}
	
	helpText := strings.Join(helpItems, " • ")
	return footerStyle.Render(helpText)
}