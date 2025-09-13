package tui

import (
	"fmt"
	"ssh-manager/internal/config"

	tea "github.com/charmbracelet/bubbletea"
)

// StartTUI initializes and starts the TUI application
func StartTUI(cfg *config.Config) error {
	// Create config manager
	configManager, err := config.NewDefaultConfigManager()
	if err != nil {
		return err
	}
	
	return StartTUIWithManager(cfg, configManager)
}

// StartTUIWithManager initializes and starts the TUI application with a specific config manager
func StartTUIWithManager(cfg *config.Config, configManager config.ConfigManager) error {
	for {
		// Create model
		model := NewModel()
		model.config = cfg
		model.SetConfigManager(configManager)
		
		// Load servers from config
		if cfg != nil {
			model.LoadServers(cfg.Servers)
		}
		
		// Create program
		p := tea.NewProgram(model, tea.WithAltScreen())
		
		// Run the program
		finalModel, err := p.Run()
		if err != nil {
			return err
		}
		
		// Check if we need to launch SSH session
		if m, ok := finalModel.(Model); ok && m.GetPendingSSHServer() != nil {
			// Launch SSH session outside of TUI
			err := m.launchSSHSession(*m.GetPendingSSHServer())
			if err != nil {
				// If SSH failed, show error and restart TUI
				model.err = err
				model.pendingSSHServer = nil
				continue
			}
			// SSH session completed successfully, restart TUI
			fmt.Println("\n🔌 SSH session ended. Returning to SSH Manager...")
			model.pendingSSHServer = nil
			model.err = nil
			model.message = ""
			continue
		}
		
		// No pending SSH session, exit normally
		return nil
	}
}

// RunWithModel runs the TUI with a pre-configured model (useful for testing)
func RunWithModel(model *Model) error {
	p := tea.NewProgram(model, tea.WithAltScreen())
	_, err := p.Run()
	return err
}