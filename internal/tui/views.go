package tui

import (
	"fmt"
	"os"
	"ssh-manager/internal/config"
	"strings"
)

// renderListView renders the main server list view
func (m Model) renderListView() string {
	// Apply width constraints
	if m.width > 0 {
		ApplyWidth(m.width)
	}
	
	var content strings.Builder
	
	// Header with version info
	var headerText string
	if len(m.servers) > 0 {
		headerText = fmt.Sprintf("SSH Manager v0.1.0 (%d servers)", len(m.servers))
	} else {
		headerText = "SSH Manager v0.1.0"
	}
	header := headerStyle.Render(headerText)
	content.WriteString(header + "\n")
	
	// Quick help hint
	if len(m.servers) == 0 {
		quickHelp := fieldDescriptionStyle.Render("Press 'a' to add your first server • Press 'F1' or '?' for help")
		content.WriteString(quickHelp + "\n\n")
	} else {
		quickHelp := fieldDescriptionStyle.Render("Press '?' for help • Use ↑/↓ to navigate • Enter to connect")
		content.WriteString(quickHelp + "\n\n")
	}
	
	// Server list
	servers := m.getDisplayServers()
	if len(servers) == 0 {
		if m.mode == SearchMode && m.searchQuery != "" {
			emptyMsg := emptyStateStyle.Render(fmt.Sprintf("🔍 No servers found matching '%s'", m.searchQuery))
			content.WriteString(emptyMsg + "\n")
			
			// Search suggestions
			searchSuggestion := fieldDescriptionStyle.Render("💡 Try searching by server name, hostname, or username")
			content.WriteString(searchSuggestion + "\n")
		} else {
			emptyMsg := emptyStateStyle.Render("📋 No servers configured yet")
			content.WriteString(emptyMsg + "\n")
			
			// Getting started help
			gettingStarted := fieldDescriptionStyle.Render("🚀 Get started: Press 'a' to add your first server")
			content.WriteString(gettingStarted + "\n")
			
			// Example
			example := fieldDescriptionStyle.Render("📝 Example: Add 'production-web' connecting to 'server.example.com'")
			content.WriteString(example + "\n")
		}
	} else {
		content.WriteString(m.renderServerList(servers))
		
		// Connection status info
		if len(servers) > 0 {
			content.WriteString("\n")
			statusInfo := fieldDescriptionStyle.Render("🔑 Key auth • 🔒 Password auth • ❓ No auth configured")
			content.WriteString(statusInfo)
		}
	}
	
	// Enhanced messages with better formatting
	if m.message != "" {
		content.WriteString("\n\n" + messageStyle.Render("✅ " + m.message))
	}
	if m.err != nil {
		content.WriteString("\n\n" + errorMessageStyle.Render("❌ " + m.err.Error()))
		
		// Add troubleshooting for connection errors
		if strings.Contains(m.err.Error(), "connect") || strings.Contains(m.err.Error(), "connection") {
			troubleshoot := fieldDescriptionStyle.Render("💡 Troubleshooting: Check network connectivity, server status, and credentials")
			content.WriteString("\n" + troubleshoot)
		}
	}
	
	// Footer with enhanced help
	footer := m.renderEnhancedFooter()
	content.WriteString("\n\n" + footer)
	
	return containerStyle.Render(content.String())
}

// renderSearchView renders the search mode view
func (m Model) renderSearchView() string {
	// Apply width constraints
	if m.width > 0 {
		ApplyWidth(m.width)
	}
	
	var content strings.Builder
	
	// Header with search results count
	var headerText string
	if m.searchQuery == "" {
		headerText = "SSH Manager - Search"
	} else {
		headerText = fmt.Sprintf("SSH Manager - Search (%d results)", len(m.filteredServers))
	}
	header := headerStyle.Render(headerText)
	content.WriteString(header + "\n\n")
	
	// Search box with cursor
	searchPrompt := searchPromptStyle.Render("Search: ")
	searchBox := searchBoxStyle.Render(searchPrompt + m.searchQuery + "█")
	content.WriteString(searchBox + "\n")
	
	// Search tips
	if m.searchQuery == "" {
		searchTip := fieldDescriptionStyle.Render("  Search by server name, host, or username")
		content.WriteString(searchTip + "\n\n")
	} else {
		content.WriteString("\n")
	}
	
	// Filtered server list
	if len(m.filteredServers) == 0 {
		var emptyMsg string
		if m.searchQuery == "" {
			emptyMsg = emptyStateStyle.Render("Start typing to search servers...")
		} else {
			emptyMsg = emptyStateStyle.Render(fmt.Sprintf("No servers found matching '%s'", m.searchQuery))
		}
		content.WriteString(emptyMsg + "\n")
	} else {
		content.WriteString(m.renderServerList(m.filteredServers))
	}
	
	// Messages
	if m.message != "" {
		content.WriteString("\n" + messageStyle.Render(m.message))
	}
	if m.err != nil {
		content.WriteString("\n" + errorMessageStyle.Render("Error: "+m.err.Error()))
	}
	
	// Search footer with enhanced help
	var helpItems []string
	if len(m.filteredServers) > 0 {
		helpItems = []string{
			"Type: search",
			"↑/↓: navigate",
			"Enter: connect",
			"Ctrl+U: clear",
			"Esc: exit",
		}
	} else {
		helpItems = []string{
			"Type: search",
			"Ctrl+U: clear",
			"Esc: exit",
		}
	}
	
	searchFooter := footerStyle.Render(strings.Join(helpItems, " • "))
	content.WriteString("\n" + searchFooter)
	
	return containerStyle.Render(content.String())
}

// renderServerList renders the list of servers
func (m Model) renderServerList(servers []config.Server) string {
	var items strings.Builder
	
	for i, server := range servers {
		var item string
		
		// Server name and connection info with highlighting
		serverName := m.highlightText(server.Name, m.searchQuery)
		connectionInfo := fmt.Sprintf("(%s@%s:%d)", 
			m.highlightText(server.User, m.searchQuery), 
			m.highlightText(server.Host, m.searchQuery), 
			server.Port)
		serverInfo := serverInfoStyle.Render(connectionInfo)
		
		// Add authentication method indicator
		var authMethod string
		if server.KeyPath != "" {
			authMethod = authKeyStyle.Render("🔑")
		} else if server.Password != "" {
			authMethod = authPasswordStyle.Render("🔒")
		} else {
			authMethod = authUnknownStyle.Render("❓")
		}
		
		// Combine all elements with proper spacing
		serverLine := fmt.Sprintf("%-20s %s %s", serverName, serverInfo, authMethod)
		
		// Apply selection style
		if i == m.cursor {
			item = selectedServerItemStyle.Render("▶ " + serverLine)
		} else {
			item = serverItemStyle.Render("  " + serverLine)
		}
		
		items.WriteString(item)
		if i < len(servers)-1 {
			items.WriteString("\n")
		}
	}
	
	return items.String()
}

// highlightText highlights search query matches in text
func (m Model) highlightText(text, query string) string {
	if query == "" || m.mode != SearchMode {
		return serverNameStyle.Render(text)
	}
	
	lowerText := strings.ToLower(text)
	lowerQuery := strings.ToLower(query)
	
	if !strings.Contains(lowerText, lowerQuery) {
		return serverNameStyle.Render(text)
	}
	
	// Find all matches and highlight them
	result := ""
	remaining := text
	lowerRemaining := lowerText
	
	for {
		index := strings.Index(lowerRemaining, lowerQuery)
		if index == -1 {
			// No more matches, add remaining text
			result += serverNameStyle.Render(remaining)
			break
		}
		
		// Add text before match
		if index > 0 {
			result += serverNameStyle.Render(remaining[:index])
		}
		
		// Add highlighted match
		match := remaining[index : index+len(query)]
		result += searchHighlightStyle.Render(match)
		
		// Update remaining text
		remaining = remaining[index+len(query):]
		lowerRemaining = lowerRemaining[index+len(query):]
	}
	
	return result
}

// renderFooter renders the help footer
func (m Model) renderFooter() string {
	var helpItems []string
	
	switch m.mode {
	case ListMode:
		if len(m.servers) > 0 {
			helpItems = []string{
				"↑/↓: navigate",
				"Enter: connect",
				"a: add",
				"e: edit",
				"d: delete",
				"/ or Ctrl+F: search",
				"q: quit",
			}
		} else {
			helpItems = []string{
				"a: add server",
				"q: quit",
			}
		}
	case SearchMode:
		helpItems = []string{
			"Type: search",
			"Enter: select",
			"Esc: exit search",
		}
	case AddMode:
		helpItems = []string{
			"Tab/↑↓: navigate",
			"Enter/Ctrl+S: save",
			"Ctrl+R: reset",
			"Esc: cancel",
		}
	case EditMode:
		helpItems = []string{
			"Tab/↑↓: navigate",
			"Enter/Ctrl+S: save",
			"Ctrl+R: reset",
			"Esc: cancel",
		}
	case DeleteConfirmMode:
		helpItems = []string{
			"y/Enter: confirm",
			"n/Esc: cancel",
		}
	}
	
	helpText := strings.Join(helpItems, " • ")
	return footerStyle.Render(helpText)
}

// renderEnhancedFooter renders an enhanced help footer with context-sensitive information
func (m Model) renderEnhancedFooter() string {
	var helpItems []string
	
	switch m.mode {
	case ListMode:
		if len(m.servers) > 0 {
			selectedServer := m.GetSelectedServer()
			if selectedServer != nil {
				// Show connection-specific help
				if selectedServer.KeyPath != "" {
					helpItems = []string{
						"↑/↓: navigate",
						"Enter: connect (key auth)",
						"a: add",
						"e: edit",
						"d: delete",
						"?: help",
						"q: quit",
					}
				} else if selectedServer.HasPassword() {
					helpItems = []string{
						"↑/↓: navigate",
						"Enter: connect (password auth)",
						"a: add",
						"e: edit",
						"d: delete",
						"?: help",
						"q: quit",
					}
				} else {
					helpItems = []string{
						"↑/↓: navigate",
						"Enter: connect (interactive auth)",
						"a: add",
						"e: edit",
						"d: delete",
						"?: help",
						"q: quit",
					}
				}
			} else {
				helpItems = []string{
					"↑/↓: navigate",
					"Enter: connect",
					"a: add",
					"e: edit",
					"d: delete",
					"/: search",
					"?: help",
					"q: quit",
				}
			}
		} else {
			helpItems = []string{
				"a: add your first server",
				"?: show help",
				"q: quit",
				"Tip: Start by adding a server configuration",
			}
		}
	case SearchMode:
		if len(m.filteredServers) > 0 {
			helpItems = []string{
				"Type: search",
				"↑/↓: navigate results",
				"Enter: connect to selected",
				"Ctrl+U: clear search",
				"Esc: exit search",
			}
		} else {
			helpItems = []string{
				"Type: search servers",
				"Ctrl+U: clear search",
				"Esc: exit search",
				"Tip: Search by name, host, or username",
			}
		}
	case AddMode:
		helpItems = []string{
			"Tab/↑↓: navigate fields",
			"Enter/Ctrl+S: save server",
			"Ctrl+R: clear form",
			"Esc: cancel",
			"F1: detailed help",
		}
	case EditMode:
		helpItems = []string{
			"Tab/↑↓: navigate fields",
			"Enter/Ctrl+S: update server",
			"Ctrl+R: reset to original",
			"Esc: cancel changes",
			"F1: detailed help",
		}
	case DeleteConfirmMode:
		helpItems = []string{
			"y/Enter: confirm deletion",
			"n/Esc: cancel",
			"Warning: This action cannot be undone",
		}
	}
	
	helpText := strings.Join(helpItems, " • ")
	return footerStyle.Render(helpText)
}

// SetError sets an error message to display
func (m *Model) SetError(err error) {
	m.err = err
	m.message = ""
}

// SetMessage sets a success message to display
func (m *Model) SetMessage(msg string) {
	m.message = msg
	m.err = nil
}

// ClearMessages clears all messages
func (m *Model) ClearMessages() {
	m.message = ""
	m.err = nil
}

// renderAddView renders the add server form view
func (m Model) renderAddView() string {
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
	}
	
	fieldDescriptions := []string{
		"Unique name to identify this server",
		"Hostname or IP address of the server",
		"SSH port (default: 22)",
		"Username for SSH connection",
		"Path to SSH private key (optional - leave empty for password auth)",
		"Password for SSH connection (optional - leave empty for key auth)",
	}
	
	for i, label := range fieldLabels {
		// Field label
		labelText := fmt.Sprintf("%-10s", label)
		if i == m.focusedInput {
			labelText = focusedLabelStyle.Render(labelText)
		} else {
			labelText = labelStyle.Render(labelText)
		}
		
		// Input field
		inputField := m.inputs[i].View()
		
		// Combine label and input
		fieldLine := labelText + " " + inputField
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
	footer := m.renderAddFooter()
	content.WriteString("\n" + footer)
	
	return containerStyle.Render(content.String())
}

// renderAddFooter renders the help footer for add mode
func (m Model) renderAddFooter() string {
	helpItems := []string{
		"Tab/↑↓: navigate fields",
		"Enter/Ctrl+S: save server",
		"Ctrl+R: clear form",
		"Esc: cancel",
	}
	
	helpText := strings.Join(helpItems, " • ")
	return footerStyle.Render(helpText)
}

// renderEditView renders the edit server form view
func (m Model) renderEditView() string {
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
	}
	
	fieldDescriptions := []string{
		"Unique name to identify this server",
		"Hostname or IP address of the server",
		"SSH port (default: 22)",
		"Username for SSH connection",
		"Path to SSH private key (optional - leave empty for password auth)",
		"Password for SSH connection (optional - leave empty for key auth)",
	}
	
	for i, label := range fieldLabels {
		// Field label
		labelText := fmt.Sprintf("%-10s", label)
		if i == m.focusedInput {
			labelText = focusedLabelStyle.Render(labelText)
		} else {
			labelText = labelStyle.Render(labelText)
		}
		
		// Input field
		inputField := m.inputs[i].View()
		
		// Combine label and input
		fieldLine := labelText + " " + inputField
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
	footer := m.renderEditFooter()
	content.WriteString("\n" + footer)
	
	return containerStyle.Render(content.String())
}

// renderEditFooter renders the help footer for edit mode
func (m Model) renderEditFooter() string {
	helpItems := []string{
		"Tab/↑↓: navigate fields",
		"Enter/Ctrl+S: update server",
		"Ctrl+R: reset form",
		"Esc: cancel",
	}
	
	helpText := strings.Join(helpItems, " • ")
	return footerStyle.Render(helpText)
}



// renderDeleteConfirmView renders the delete confirmation dialog
func (m Model) renderDeleteConfirmView() string {
	// Apply width constraints
	if m.width > 0 {
		ApplyWidth(m.width)
	}
	
	var content strings.Builder
	
	// Header
	header := headerStyle.Render("Delete Server")
	content.WriteString(header + "\n\n")
	
	// Warning message
	warningMsg := errorMessageStyle.Render("⚠️  WARNING: This action cannot be undone!")
	content.WriteString(warningMsg + "\n\n")
	
	// Server details
	if server, err := m.config.FindServer(m.deleteServerName); err == nil {
		serverDetails := fmt.Sprintf("Server: %s\nHost: %s@%s:%d", 
			server.Name, server.User, server.Host, server.Port)
		detailsText := labelStyle.Render(serverDetails)
		content.WriteString(detailsText + "\n\n")
	}
	
	// Confirmation prompt
	promptText := "Are you sure you want to delete this server configuration?"
	prompt := labelStyle.Render(promptText)
	content.WriteString(prompt + "\n\n")
	
	// Options
	optionsText := "Press 'y' or Enter to confirm, 'n' or Esc to cancel"
	options := fieldDescriptionStyle.Render(optionsText)
	content.WriteString(options + "\n")
	
	// Messages
	if m.message != "" {
		content.WriteString("\n" + messageStyle.Render(m.message))
	}
	if m.err != nil {
		content.WriteString("\n" + errorMessageStyle.Render("Error: "+m.err.Error()))
	}
	
	// Footer
	footer := m.renderDeleteFooter()
	content.WriteString("\n" + footer)
	
	return containerStyle.Render(content.String())
}

// renderDeleteFooter renders the help footer for delete confirmation mode
func (m Model) renderDeleteFooter() string {
	helpItems := []string{
		"y/Enter: confirm delete",
		"n/Esc: cancel",
	}
	
	helpText := strings.Join(helpItems, " • ")
	return footerStyle.Render(helpText)
}

// getFieldValidationIcon returns a validation icon for form fields
func (m Model) getFieldValidationIcon(fieldIndex int) string {
	if fieldIndex >= len(m.inputs) {
		return ""
	}
	
	value := strings.TrimSpace(m.inputs[fieldIndex].Value())
	
	switch fieldIndex {
	case 0: // Name
		if value == "" {
			return ""
		}
		// Check for valid characters and uniqueness
		if m.isValidServerName(value) && !m.serverNameExists(value) {
			return validationSuccessStyle.Render("✓")
		}
		return validationErrorStyle.Render("✗")
		
	case 1: // Host
		if value == "" {
			return ""
		}
		if m.isValidHost(value) {
			return validationSuccessStyle.Render("✓")
		}
		return validationErrorStyle.Render("✗")
		
	case 2: // Port
		if value == "" {
			return validationWarningStyle.Render("⚠") // Will use default
		}
		if m.isValidPort(value) {
			return validationSuccessStyle.Render("✓")
		}
		return validationErrorStyle.Render("✗")
		
	case 3: // User
		if value == "" {
			return ""
		}
		if len(value) > 0 {
			return validationSuccessStyle.Render("✓")
		}
		return validationErrorStyle.Render("✗")
		
	case 4: // Key Path
		if value == "" {
			return "" // Optional field
		}
		if m.isValidKeyPath(value) {
			return validationSuccessStyle.Render("✓")
		}
		return validationErrorStyle.Render("✗")
		
	case 5: // Password
		if value == "" {
			return "" // Optional field
		}
		if len(value) >= 1 {
			return validationSuccessStyle.Render("✓")
		}
		return validationErrorStyle.Render("✗")
	}
	
	return ""
}

// isValidServerName checks if server name is valid
func (m Model) isValidServerName(name string) bool {
	if len(name) == 0 || len(name) > 50 {
		return false
	}
	
	// Allow letters, numbers, hyphens, and underscores
	for _, char := range name {
		if !((char >= 'a' && char <= 'z') || 
			 (char >= 'A' && char <= 'Z') || 
			 (char >= '0' && char <= '9') || 
			 char == '-' || char == '_') {
			return false
		}
	}
	
	return true
}

// serverNameExists checks if server name already exists
func (m Model) serverNameExists(name string) bool {
	for _, server := range m.servers {
		if server.Name == name && (m.mode != EditMode || name != m.editingServerName) {
			return true
		}
	}
	return false
}

// isValidHost checks if host is valid
func (m Model) isValidHost(host string) bool {
	// Simple validation - could be enhanced
	return len(host) > 0 && len(host) <= 253
}

// isValidPort checks if port is valid
func (m Model) isValidPort(portStr string) bool {
	if portStr == "" {
		return true // Will use default
	}
	
	port := 0
	if _, err := fmt.Sscanf(portStr, "%d", &port); err != nil {
		return false
	}
	
	return port > 0 && port <= 65535
}

// isValidKeyPath checks if key path is valid
func (m Model) isValidKeyPath(keyPath string) bool {
	if keyPath == "" {
		return true // Optional
	}
	
	// Expand tilde
	if strings.HasPrefix(keyPath, "~/") {
		if homeDir, err := os.UserHomeDir(); err == nil {
			keyPath = strings.Replace(keyPath, "~", homeDir, 1)
		}
	}
	
	// Check if file exists
	if _, err := os.Stat(keyPath); err != nil {
		return false
	}
	
	return true
}

// enhanceErrorMessage provides more detailed error messages
func (m Model) enhanceErrorMessage(errorMsg string) string {
	switch {
	case strings.Contains(errorMsg, "server name is required"):
		return "Server name is required. Please enter a unique name to identify this server."
		
	case strings.Contains(errorMsg, "host is required"):
		return "Host is required. Please enter the server's hostname or IP address."
		
	case strings.Contains(errorMsg, "username is required"):
		return "Username is required. Please enter the SSH username for this server."
		
	case strings.Contains(errorMsg, "invalid port number"):
		return "Invalid port number. Please enter a number between 1 and 65535 (default: 22)."
		
	case strings.Contains(errorMsg, "already exists"):
		return "A server with this name already exists. Please choose a different name."
		
	case strings.Contains(errorMsg, "either SSH key path or password must be provided"):
		return "Authentication method required. Please provide either an SSH key path or password."
		
	case strings.Contains(errorMsg, "key file not found"):
		return "SSH key file not found. Please check the file path or use password authentication."
		
	case strings.Contains(errorMsg, "failed to encrypt password"):
		return "Failed to encrypt password. Please try again or contact support if the issue persists."
		
	default:
		return errorMsg
	}
}

// getErrorSuggestion provides helpful suggestions for common errors
func (m Model) getErrorSuggestion(errorMsg string) string {
	switch {
	case strings.Contains(errorMsg, "server name"):
		return "Try using letters, numbers, hyphens, and underscores only (e.g., 'web-server-01')."
		
	case strings.Contains(errorMsg, "host"):
		return "Use a valid hostname (server.example.com) or IP address (192.168.1.100)."
		
	case strings.Contains(errorMsg, "port"):
		return "Common SSH ports: 22 (default), 2222, 22000. Leave empty to use default port 22."
		
	case strings.Contains(errorMsg, "key file"):
		return "Check if the file exists and you have read permissions. Common locations: ~/.ssh/id_rsa, ~/.ssh/id_ed25519"
		
	case strings.Contains(errorMsg, "authentication"):
		return "You can use either SSH keys (more secure) or passwords. SSH keys are recommended for better security."
		
	case strings.Contains(errorMsg, "already exists"):
		return "Try adding a suffix like '-prod', '-dev', or '-backup' to make the name unique."
		
	default:
		return ""
	}
}

// getFormValidationSummary provides a summary of form validation status
func (m Model) getFormValidationSummary() string {
	name := strings.TrimSpace(m.inputs[0].Value())
	host := strings.TrimSpace(m.inputs[1].Value())
	user := strings.TrimSpace(m.inputs[3].Value())
	keyPath := strings.TrimSpace(m.inputs[4].Value())
	password := strings.TrimSpace(m.inputs[5].Value())
	
	var issues []string
	
	if name == "" {
		issues = append(issues, "server name")
	}
	if host == "" {
		issues = append(issues, "host")
	}
	if user == "" {
		issues = append(issues, "username")
	}
	if keyPath == "" && password == "" {
		issues = append(issues, "authentication method (key or password)")
	}
	
	if len(issues) == 0 {
		return "✅ All required fields completed. Ready to save!"
	}
	
	if len(issues) == 1 {
		return fmt.Sprintf("⚠️  Missing: %s", issues[0])
	}
	
	return fmt.Sprintf("⚠️  Missing: %s", strings.Join(issues, ", "))
}

// renderEnhancedAddFooter renders an enhanced help footer for add mode
func (m Model) renderEnhancedAddFooter() string {
	var helpItems []string
	
	// Context-sensitive help based on focused field
	switch m.focusedInput {
	case 0: // Name field
		helpItems = []string{
			"Tab/↑↓: navigate",
			"Enter: save",
			"Ctrl+R: clear",
			"Esc: cancel",
			"Tip: Use descriptive names like 'prod-web' or 'dev-db'",
		}
	case 1: // Host field
		helpItems = []string{
			"Tab/↑↓: navigate",
			"Enter: save",
			"Ctrl+R: clear",
			"Esc: cancel",
			"Tip: Use FQDN or IP address",
		}
	case 2: // Port field
		helpItems = []string{
			"Tab/↑↓: navigate",
			"Enter: save",
			"Ctrl+R: clear",
			"Esc: cancel",
			"Tip: Leave empty for default port 22",
		}
	case 4: // Key path field
		helpItems = []string{
			"Tab/↑↓: navigate",
			"Enter: save",
			"Ctrl+R: clear",
			"Esc: cancel",
			"Tip: Use ~/.ssh/id_rsa or ~/.ssh/id_ed25519",
		}
	case 5: // Password field
		helpItems = []string{
			"Tab/↑↓: navigate",
			"Enter: save",
			"Ctrl+R: clear",
			"Esc: cancel",
			"Tip: SSH keys are more secure than passwords",
		}
	case 6: // Checkbox
		helpItems = []string{
			"Space: toggle",
			"Tab/↑↓: navigate",
			"Enter: save",
			"Esc: cancel",
			"Tip: Passwords are encrypted with AES-256",
		}
	default:
		helpItems = []string{
			"Tab/↑↓: navigate fields",
			"Enter/Ctrl+S: save server",
			"Ctrl+R: clear form",
			"Esc: cancel",
			"F1: show help",
		}
	}
	
	helpText := strings.Join(helpItems, " • ")
	return footerStyle.Render(helpText)
}



// renderHelpView renders the comprehensive help screen
func (m Model) renderHelpView() string {
	// Apply width constraints
	if m.width > 0 {
		ApplyWidth(m.width)
	}
	
	var content strings.Builder
	
	// Header
	header := headerStyle.Render("SSH Manager - Help & Keyboard Shortcuts")
	content.WriteString(header + "\n\n")
	
	// Version info
	versionInfo := labelStyle.Render("Version: 0.1.0 • Built with Go and Bubble Tea")
	content.WriteString(versionInfo + "\n\n")
	
	// Main navigation section
	navSection := focusedLabelStyle.Render("📋 MAIN NAVIGATION")
	content.WriteString(navSection + "\n")
	
	navHelp := []string{
		"↑/↓ or k/j        Navigate server list",
		"Enter             Connect to selected server",
		"a                 Add new server",
		"e                 Edit selected server",
		"d                 Delete selected server",
		"/ or Ctrl+F       Search servers",
		"? or F1           Show this help screen",
		"q or Ctrl+C       Quit application",
	}
	
	for _, item := range navHelp {
		content.WriteString(fieldDescriptionStyle.Render("  " + item) + "\n")
	}
	
	content.WriteString("\n")
	
	// Search section
	searchSection := focusedLabelStyle.Render("🔍 SEARCH MODE")
	content.WriteString(searchSection + "\n")
	
	searchHelp := []string{
		"Type              Search by name, host, or username",
		"↑/↓               Navigate search results",
		"Enter             Connect to selected result",
		"Ctrl+U            Clear search query",
		"Esc               Exit search mode",
	}
	
	for _, item := range searchHelp {
		content.WriteString(fieldDescriptionStyle.Render("  " + item) + "\n")
	}
	
	content.WriteString("\n")
	
	// Form editing section
	formSection := focusedLabelStyle.Render("📝 FORM EDITING (Add/Edit Server)")
	content.WriteString(formSection + "\n")
	
	formHelp := []string{
		"Tab or ↓          Move to next field",
		"Shift+Tab or ↑    Move to previous field",
		"Space             Toggle checkbox (password saving)",
		"Enter or Ctrl+S   Save server configuration",
		"Ctrl+R            Reset/clear form",
		"Esc               Cancel and return to list",
	}
	
	for _, item := range formHelp {
		content.WriteString(fieldDescriptionStyle.Render("  " + item) + "\n")
	}
	
	content.WriteString("\n")
	
	// Authentication section
	authSection := focusedLabelStyle.Render("🔐 AUTHENTICATION METHODS")
	content.WriteString(authSection + "\n")
	
	authHelp := []string{
		"SSH Key Auth      More secure, uses private key files",
		"Password Auth     Uses encrypted password storage",
		"Interactive Auth  Prompts for password when connecting",
		"",
		"Key Locations:    ~/.ssh/id_rsa, ~/.ssh/id_ed25519",
		"Encryption:       AES-256-GCM for stored passwords",
	}
	
	for _, item := range authHelp {
		if item == "" {
			content.WriteString("\n")
		} else {
			content.WriteString(fieldDescriptionStyle.Render("  " + item) + "\n")
		}
	}
	
	content.WriteString("\n")
	
	// Troubleshooting section
	troubleSection := focusedLabelStyle.Render("🔧 TROUBLESHOOTING")
	content.WriteString(troubleSection + "\n")
	
	troubleHelp := []string{
		"Connection Failed    Check network, hostname, and port",
		"Auth Failed          Verify username, password, or key path",
		"Key Not Found        Check file path and permissions",
		"Permission Denied    Verify user has SSH access",
		"Timeout              Check network connectivity",
		"",
		"Config Location:     ~/.ssh-manager/config.json",
		"Log Files:           Check terminal output for details",
	}
	
	for _, item := range troubleHelp {
		if item == "" {
			content.WriteString("\n")
		} else {
			content.WriteString(fieldDescriptionStyle.Render("  " + item) + "\n")
		}
	}
	
	content.WriteString("\n")
	
	// Tips section
	tipsSection := focusedLabelStyle.Render("💡 TIPS & BEST PRACTICES")
	content.WriteString(tipsSection + "\n")
	
	tips := []string{
		"• Use descriptive server names (e.g., 'prod-web-01', 'dev-database')",
		"• SSH keys are more secure than passwords",
		"• Test connections after adding servers",
		"• Use search to quickly find servers in large lists",
		"• Export/import configs to sync between machines",
		"• Keep SSH keys in standard locations (~/.ssh/)",
	}
	
	for _, tip := range tips {
		content.WriteString(fieldDescriptionStyle.Render("  " + tip) + "\n")
	}
	
	// Footer
	content.WriteString("\n")
	helpFooter := footerStyle.Render("Press Esc or q to return to main screen • Press ? anytime for help")
	content.WriteString(helpFooter)
	
	return containerStyle.Render(content.String())
}