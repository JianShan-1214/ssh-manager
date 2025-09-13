package tui

import (
	"fmt"
	"strings"
	"ssh-manager/internal/config"

	tea "github.com/charmbracelet/bubbletea"
)

// handleKeyPress processes keyboard input based on current mode
func (m Model) handleKeyPress(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.mode {
	case ListMode:
		return m.handleListModeKeys(msg)
	case SearchMode:
		return m.handleSearchModeKeys(msg)
	case AddMode:
		return m.handleAddModeKeys(msg)
	case EditMode:
		return m.handleEditModeKeys(msg)
	case DeleteConfirmMode:
		return m.handleDeleteConfirmModeKeys(msg)
	case HelpMode:
		return m.handleHelpModeKeys(msg)
	default:
		return m, nil
	}
}

// handleListModeKeys handles keyboard input in list mode
func (m Model) handleListModeKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	servers := m.getDisplayServers()
	
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
		
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
		
	case "down", "j":
		if m.cursor < len(servers)-1 {
			m.cursor++
		}
		
	case "enter":
		// Connect to selected server
		if selected := m.GetSelectedServer(); selected != nil {
			return m, m.connectToServer(*selected)
		}
		
	case "a":
		// Add new server
		m.enterAddMode()
		
	case "e":
		// Edit selected server
		if selected := m.GetSelectedServer(); selected != nil {
			m.enterEditMode(*selected)
		}
		
	case "d":
		// Delete selected server
		if selected := m.GetSelectedServer(); selected != nil {
			m.enterDeleteConfirmMode(selected.Name)
		}
		
	case "/", "ctrl+f":
		// Enter search mode
		m.mode = SearchMode
		m.searchQuery = ""
		m.filteredServers = m.servers
		m.cursor = 0
		
	case "?", "f1":
		// Show help screen
		m.mode = HelpMode
		
	case "esc":
		// Clear message
		m.message = ""
		m.err = nil
	}
	
	return m, nil
}

// handleSearchModeKeys handles keyboard input in search mode
func (m Model) handleSearchModeKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		// Exit search mode
		m.mode = ListMode
		m.searchQuery = ""
		m.filteredServers = m.servers
		m.cursor = 0
		
	case "enter":
		// Connect to selected server if available, or exit search mode
		if len(m.filteredServers) > 0 && m.cursor < len(m.filteredServers) {
			selectedServer := m.filteredServers[m.cursor]
			// Exit search mode first
			m.mode = ListMode
			// Find the server in the original list and set cursor
			for i, server := range m.servers {
				if server.Name == selectedServer.Name {
					m.cursor = i
					break
				}
			}
			// Connect to the server
			return m, m.connectToServer(selectedServer)
		} else {
			// Just exit search mode if no results
			m.mode = ListMode
		}
		
	case "up", "k":
		// Navigate up in search results
		if len(m.filteredServers) > 0 && m.cursor > 0 {
			m.cursor--
		}
		
	case "down", "j":
		// Navigate down in search results
		if len(m.filteredServers) > 0 && m.cursor < len(m.filteredServers)-1 {
			m.cursor++
		}
		
	case "backspace":
		if len(m.searchQuery) > 0 {
			m.searchQuery = m.searchQuery[:len(m.searchQuery)-1]
			m.filterServers()
		}
		
	case "ctrl+u":
		// Clear entire search query
		m.searchQuery = ""
		m.filterServers()
		
	default:
		// Add character to search query
		if len(msg.String()) == 1 && msg.String() >= " " && msg.String() <= "~" {
			m.searchQuery += msg.String()
			m.filterServers()
		}
	}
	
	return m, nil
}

// filterServers filters the server list based on search query
func (m *Model) filterServers() {
	if m.searchQuery == "" {
		m.filteredServers = m.servers
		m.cursor = 0
		return
	}
	
	query := strings.ToLower(strings.TrimSpace(m.searchQuery))
	m.filteredServers = []config.Server{}
	
	// Split query into words for multi-word search
	queryWords := strings.Fields(query)
	
	for _, server := range m.servers {
		// Create searchable text combining all relevant fields
		searchableText := strings.ToLower(fmt.Sprintf("%s %s %s %s:%d", 
			server.Name, server.Host, server.User, server.Host, server.Port))
		
		// Check if all query words match
		allWordsMatch := true
		for _, word := range queryWords {
			if !strings.Contains(searchableText, word) {
				allWordsMatch = false
				break
			}
		}
		
		if allWordsMatch {
			m.filteredServers = append(m.filteredServers, server)
		}
	}
	
	// Reset cursor if it's out of bounds
	if m.cursor >= len(m.filteredServers) {
		m.cursor = 0
	}
}

// handleAddModeKeys handles keyboard input in add mode
func (m Model) handleAddModeKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC:
		return m, tea.Quit
		
	case tea.KeyEsc:
		// Cancel add mode and return to list
		m.mode = ListMode
		m.clearForm()
		m.err = nil
		m.message = ""
		
	case tea.KeyTab, tea.KeyDown:
		// Move to next input field
		m.nextInput()
		
	case tea.KeyShiftTab, tea.KeyUp:
		// Move to previous input field
		m.prevInput()
		
	case tea.KeySpace:
		// Toggle checkbox if on the "Save Password" field
		if m.focusedInput == 6 {
			m.savePassword = !m.savePassword
		}
		
	case tea.KeyEnter, tea.KeyCtrlS:
		// Save the server
		if err := m.validateAndSaveServer(); err != nil {
			m.err = err
			m.message = ""
		} else {
			serverName := m.inputs[0].Value()
			m.message = fmt.Sprintf("Server '%s' added successfully!", serverName)
			m.err = nil
			m.mode = ListMode
			m.clearForm()
			
			// Move cursor to the newly added server
			for i, server := range m.servers {
				if server.Name == serverName {
					m.cursor = i
					break
				}
			}
		}
		
	case tea.KeyCtrlR:
		// Reset/clear the form
		m.clearForm()
		m.focusedInput = 0
		m.savePassword = false
		m.inputs[0].Focus()
		for i := 1; i < len(m.inputs); i++ {
			m.inputs[i].Blur()
		}
		m.err = nil
		m.message = "Form cleared"
	}
	
	return m, nil
}

// handleEditModeKeys handles keyboard input in edit mode
func (m Model) handleEditModeKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC:
		return m, tea.Quit
		
	case tea.KeyEsc:
		// Cancel edit mode and return to list
		m.mode = ListMode
		m.editingServerName = ""
		m.clearForm()
		m.err = nil
		m.message = ""
		
	case tea.KeyTab, tea.KeyDown:
		// Move to next input field
		m.nextInput()
		
	case tea.KeyShiftTab, tea.KeyUp:
		// Move to previous input field
		m.prevInput()
		
	case tea.KeySpace:
		// Toggle checkbox if on the "Save Password" field
		if m.focusedInput == 6 {
			m.savePassword = !m.savePassword
		}
		
	case tea.KeyEnter, tea.KeyCtrlS:
		// Update the server
		if err := m.validateAndUpdateServer(); err != nil {
			m.err = err
			m.message = ""
		} else {
			serverName := m.inputs[0].Value()
			m.message = fmt.Sprintf("Server '%s' updated successfully!", serverName)
			m.err = nil
			m.mode = ListMode
			m.editingServerName = ""
			m.clearForm()
			
			// Move cursor to the updated server
			for i, server := range m.servers {
				if server.Name == serverName {
					m.cursor = i
					break
				}
			}
		}
		
	case tea.KeyCtrlR:
		// Reset form to original values
		if originalServer, err := m.config.FindServer(m.editingServerName); err == nil {
			m.inputs[0].SetValue(originalServer.Name)
			m.inputs[1].SetValue(originalServer.Host)
			m.inputs[2].SetValue(fmt.Sprintf("%d", originalServer.Port))
			m.inputs[3].SetValue(originalServer.User)
			m.inputs[4].SetValue(originalServer.KeyPath)
			m.savePassword = originalServer.SavePassword
			m.err = nil
			m.message = "Form reset to original values"
		}
	}
	
	return m, nil
}

// handleDeleteConfirmModeKeys handles keyboard input in delete confirmation mode
func (m Model) handleDeleteConfirmModeKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
		
	case "esc", "n":
		// Cancel delete and return to list
		m.mode = ListMode
		m.deleteServerName = ""
		m.err = nil
		m.message = ""
		
	case "y", "enter":
		// Confirm delete
		if err := m.deleteServer(m.deleteServerName); err != nil {
			m.err = err
			m.message = ""
		} else {
			m.message = fmt.Sprintf("Server '%s' deleted successfully!", m.deleteServerName)
			m.err = nil
		}
		m.mode = ListMode
		m.deleteServerName = ""
	}
	
	return m, nil
}

// connectToServer initiates a connection to the specified server
func (m Model) connectToServer(server config.Server) tea.Cmd {
	return func() tea.Msg {
		// First, send a message that connection is starting
		return connectionStartMsg{serverName: server.Name}
	}
}

// handleHelpModeKeys handles keyboard input in help mode
func (m Model) handleHelpModeKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "esc", "ctrl+c":
		// Return to list mode
		m.mode = ListMode
		m.err = nil
		m.message = ""
		
	case "?", "f1":
		// Stay in help mode (allow toggling)
		return m, nil
	}
	
	return m, nil
}