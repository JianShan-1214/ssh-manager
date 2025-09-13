package tui

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
	"ssh-manager/internal/config"
	"ssh-manager/internal/ssh"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// ViewMode represents the current view state
type ViewMode int

const (
	ListMode ViewMode = iota
	AddMode
	EditMode
	SearchMode
	DeleteConfirmMode
	HelpMode
)

// Model represents the Bubble Tea application model
type Model struct {
	// Core state
	servers []config.Server
	cursor  int
	mode    ViewMode
	
	// Configuration
	config *config.Config
	configManager ConfigManager
	
	// UI state
	width  int
	height int
	
	// Search state
	searchQuery string
	filteredServers []config.Server
	
	// Add/Edit form state
	inputs []textinput.Model
	focusedInput int
	editingServerName string // Name of server being edited
	savePassword bool        // Whether to save password securely
	
	// Delete confirmation state
	deleteServerName string // Name of server to delete
	
	// SSH session state
	pendingSSHServer *config.Server // Server to connect to after TUI exits
	
	// Error handling
	err error
	message string
}

// NewModel creates a new TUI model
func NewModel() *Model {
	m := &Model{
		servers: []config.Server{},
		cursor:  0,
		mode:    ListMode,
		config:  &config.Config{},
	}
	m.initFormInputs()
	return m
}

// initFormInputs initializes the form input fields
func (m *Model) initFormInputs() {
	m.inputs = make([]textinput.Model, 6)
	
	// Server name input
	m.inputs[0] = textinput.New()
	m.inputs[0].Placeholder = "e.g., production-server"
	m.inputs[0].Focus()
	m.inputs[0].CharLimit = 50
	m.inputs[0].Width = 35
	
	// Host input
	m.inputs[1] = textinput.New()
	m.inputs[1].Placeholder = "e.g., 192.168.1.100 or server.example.com"
	m.inputs[1].CharLimit = 100
	m.inputs[1].Width = 35
	
	// Port input
	m.inputs[2] = textinput.New()
	m.inputs[2].Placeholder = "22"
	m.inputs[2].CharLimit = 5
	m.inputs[2].Width = 10
	
	// User input
	m.inputs[3] = textinput.New()
	m.inputs[3].Placeholder = "e.g., admin, root, ubuntu"
	m.inputs[3].CharLimit = 50
	m.inputs[3].Width = 35
	
	// Key path input
	m.inputs[4] = textinput.New()
	m.inputs[4].Placeholder = "~/.ssh/id_rsa (optional - leave empty for password auth)"
	m.inputs[4].CharLimit = 200
	m.inputs[4].Width = 50
	
	// Password input
	m.inputs[5] = textinput.New()
	m.inputs[5].Placeholder = "Password (optional - leave empty for key auth)"
	m.inputs[5].EchoMode = textinput.EchoPassword
	m.inputs[5].EchoCharacter = '•'
	m.inputs[5].CharLimit = 100
	m.inputs[5].Width = 35
	
	m.focusedInput = 0
	m.savePassword = false // Default to not saving password
}

// Init initializes the model
func (m Model) Init() tea.Cmd {
	return nil
}

// Update handles messages and updates the model
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
		
	case tea.KeyMsg:
		// Update form inputs first if in add or edit mode
		if m.mode == AddMode || m.mode == EditMode {
			cmd := m.updateInputs(msg)
			// Then handle key press for navigation and special keys
			newModel, keyCmd := m.handleKeyPress(msg)
			// Combine commands if both exist
			if cmd != nil && keyCmd != nil {
				return newModel, tea.Batch(cmd, keyCmd)
			} else if cmd != nil {
				return newModel, cmd
			} else if keyCmd != nil {
				return newModel, keyCmd
			}
			return newModel, nil
		} else {
			// For other modes, handle key press normally
			return m.handleKeyPress(msg)
		}
		
	case connectionStartMsg:
		return m.handleConnectionStart(msg)
		
	case connectionProgressMsg:
		m.message = fmt.Sprintf("[%s] %s", msg.serverName, msg.message)
		m.err = nil
		return m, nil
		
	case connectionSuccessMsg:
		m.message = fmt.Sprintf("✓ Successfully connected to %s", msg.serverName)
		m.err = nil
		return m, nil
		
	case connectionErrorMsg:
		m.message = ""
		if msg.details != "" {
			m.err = fmt.Errorf("Failed to connect to %s: %s\nDetails: %s", msg.serverName, msg.err, msg.details)
		} else {
			m.err = fmt.Errorf("Failed to connect to %s: %v", msg.serverName, msg.err)
		}
		return m, nil
		
	case launchSSHMsg:
		// Store server info and quit TUI to launch SSH externally
		m.pendingSSHServer = &msg.server
		return m, tea.Quit
	}
	
	return m, nil
}

// updateInputs updates the form inputs
func (m *Model) updateInputs(msg tea.Msg) tea.Cmd {
	cmds := make([]tea.Cmd, len(m.inputs))
	
	// Only update the focused input
	if m.focusedInput >= 0 && m.focusedInput < len(m.inputs) {
		m.inputs[m.focusedInput], cmds[m.focusedInput] = m.inputs[m.focusedInput].Update(msg)
	}
	
	return tea.Batch(cmds...)
}

// View renders the current view
func (m Model) View() string {
	switch m.mode {
	case ListMode:
		return m.renderListView()
	case SearchMode:
		return m.renderSearchView()
	case AddMode:
		return m.renderAddViewWithPasswordOption()
	case EditMode:
		return m.renderEditViewWithPasswordOption()
	case DeleteConfirmMode:
		return m.renderDeleteConfirmView()
	case HelpMode:
		return m.renderHelpView()
	default:
		return m.renderListView()
	}
}

// LoadServers loads servers from configuration
func (m *Model) LoadServers(servers []config.Server) {
	m.servers = servers
	m.filteredServers = servers
	if m.cursor >= len(m.servers) {
		m.cursor = 0
	}
}

// GetSelectedServer returns the currently selected server
func (m Model) GetSelectedServer() *config.Server {
	servers := m.getDisplayServers()
	if len(servers) == 0 || m.cursor >= len(servers) {
		return nil
	}
	return &servers[m.cursor]
}

// getDisplayServers returns the servers to display based on current mode
func (m Model) getDisplayServers() []config.Server {
	if m.mode == SearchMode && m.searchQuery != "" {
		return m.filteredServers
	}
	return m.servers
}

// Connection message types
type connectionStartMsg struct {
	serverName string
}

type connectionProgressMsg struct {
	serverName string
	status     string
	message    string
}

type connectionSuccessMsg struct {
	serverName string
}

type connectionErrorMsg struct {
	serverName string
	err        error
	details    string
}

type launchSSHMsg struct {
	server config.Server
}

// handleConnectionStart handles the start of a connection attempt
func (m Model) handleConnectionStart(msg connectionStartMsg) (tea.Model, tea.Cmd) {
	m.message = fmt.Sprintf("Connecting to %s...", msg.serverName)
	m.err = nil
	
	// Find the server configuration
	var server *config.Server
	for _, s := range m.servers {
		if s.Name == msg.serverName {
			server = &s
			break
		}
	}
	
	if server == nil {
		return m, func() tea.Msg {
			return connectionErrorMsg{
				serverName: msg.serverName,
				err:        fmt.Errorf("server configuration not found"),
			}
		}
	}
	
	// Start the actual connection process
	return m, m.performConnection(*server)
}

// performConnection performs the actual SSH connection
func (m Model) performConnection(server config.Server) tea.Cmd {
	return func() tea.Msg {
		// Create SSH client with enhanced error handling
		client := ssh.NewClient()
		defer client.Close()
		
		// Create progress channel for connection updates
		progressChan := make(chan ssh.ConnectionProgress, 10)
		
		// Start connection with progress reporting in a goroutine
		go func() {
			defer close(progressChan)
			
			// Set up a custom password prompt that works in TUI context
			// For servers with stored passwords, this won't be called
			// For servers without stored passwords, we'll need interactive input
			client.SetPasswordPrompt(func(prompt string) (string, error) {
				// This should only be called if no stored password is available
				// In TUI mode, we can't easily prompt for passwords interactively
				// So we'll return an error suggesting the user store the password
				return "", fmt.Errorf("no stored password found - please add password via 'Edit Server' option")
			})
			
			err := client.ConnectWithProgress(server, 30*time.Second, progressChan)
			if err != nil {
				// Send final error message
				select {
				case progressChan <- ssh.ConnectionProgress{
					Status:  ssh.StatusFailed,
					Message: "Connection failed",
					Error:   err,
				}:
				default:
				}
			}
		}()
		
		// Process progress updates
		var lastProgress ssh.ConnectionProgress
		for progress := range progressChan {
			lastProgress = progress
			
			// Send progress update to TUI
			if progress.Status == ssh.StatusFailed {
				break
			}
		}
		
		// Handle final result
		if lastProgress.Status == ssh.StatusFailed {
			return connectionErrorMsg{
				serverName: server.Name,
				err:        lastProgress.Error,
				details:    m.getDetailedErrorMessage(lastProgress.Error),
			}
		}
		
		// If connection test succeeds, signal to launch SSH session
		return launchSSHMsg{server: server}
	}
}

// getDetailedErrorMessage provides detailed error messages for common SSH connection issues
func (m Model) getDetailedErrorMessage(err error) string {
	if err == nil {
		return ""
	}
	
	errorStr := err.Error()
	
	switch {
	case strings.Contains(errorStr, "connection refused"):
		return "The SSH service may not be running on the target host, or the port may be blocked by a firewall. Try: telnet <host> <port> to test connectivity."
	case strings.Contains(errorStr, "no route to host"):
		return "The host is unreachable. Check the IP address/hostname and network connectivity. Try: ping <host> to test basic connectivity."
	case strings.Contains(errorStr, "timeout"):
		return "Connection timed out. The host may be down, network latency is too high, or firewall is dropping packets."
	case strings.Contains(errorStr, "authentication failed"):
		return "Authentication failed. Check your username, password, or SSH key configuration. Verify the user exists on the target system."
	case strings.Contains(errorStr, "permission denied"):
		return "Permission denied. Verify your credentials and ensure the user has SSH access. Check /etc/ssh/sshd_config on the server."
	case strings.Contains(errorStr, "key not found"):
		return "SSH key file not found. Check the key path in your server configuration. Common locations: ~/.ssh/id_rsa, ~/.ssh/id_ed25519"
	case strings.Contains(errorStr, "invalid key"):
		return "Invalid SSH key format or the key is corrupted. Try regenerating your SSH key with: ssh-keygen -t ed25519"
	case strings.Contains(errorStr, "host key verification failed"):
		return "Host key verification failed. The server's host key may have changed. Remove old key with: ssh-keygen -R <hostname>"
	case strings.Contains(errorStr, "network unreachable"):
		return "Network unreachable. Check your internet connection and DNS resolution. Try: nslookup <hostname>"
	case strings.Contains(errorStr, "port"):
		return "Port-related error. Verify the SSH port is correct (default: 22). Check if the port is open with: nmap -p <port> <host>"
	default:
		return "Check your network connection and server configuration. Enable verbose SSH logging with -v flag for more details."
	}
}

// launchSSHSession launches an SSH session
func (m Model) launchSSHSession(server config.Server) error {
	// If we have a password (stored or encrypted), use Go SSH client for better password handling
	if server.HasPassword() {
		return m.launchGoSSHSession(server)
	}
	
	// Otherwise use external SSH command (for key auth or interactive password)
	return m.launchExternalSSHSession(server)
}

// launchGoSSHSession uses Go's SSH client for password authentication
func (m Model) launchGoSSHSession(server config.Server) error {
	fmt.Printf("\n🔐 Connecting to %s@%s with stored password...\n", server.User, server.Host)
	
	// Create SSH client
	client := ssh.NewClient()
	defer client.Close()
	
	// Connect using stored password
	err := client.ConnectWithTimeout(server, 30*time.Second)
	if err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}
	
	fmt.Printf("✅ Connected successfully! Starting interactive session...\n\n")
	
	// Start interactive session
	return client.StartInteractiveSession()
}

// launchExternalSSHSession uses external SSH command
func (m Model) launchExternalSSHSession(server config.Server) error {
	args := []string{
		"-o", "StrictHostKeyChecking=no",
		"-o", "UserKnownHostsFile=/dev/null",
		"-p", fmt.Sprintf("%d", server.Port),
	}
	
	// Add key file if specified
	if server.KeyPath != "" {
		// Expand tilde to home directory
		keyPath := server.KeyPath
		if strings.HasPrefix(keyPath, "~/") {
			homeDir, err := os.UserHomeDir()
			if err == nil {
				keyPath = strings.Replace(keyPath, "~", homeDir, 1)
			}
		}
		args = append(args, "-i", keyPath)
	}
	
	args = append(args, fmt.Sprintf("%s@%s", server.User, server.Host))
	cmd := exec.Command("ssh", args...)
	
	// Set up command I/O
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	
	// Run the SSH command
	return cmd.Run()
}

// enterAddMode switches to add mode and resets form
func (m *Model) enterAddMode() {
	m.mode = AddMode
	m.focusedInput = 0
	m.clearForm()
	m.inputs[0].Focus()
	for i := 1; i < len(m.inputs); i++ {
		m.inputs[i].Blur()
	}
	m.err = nil
	m.message = ""
}

// clearForm clears all form inputs
func (m *Model) clearForm() {
	for i := range m.inputs {
		m.inputs[i].SetValue("")
	}
}

// nextInput moves focus to the next input field
func (m *Model) nextInput() {
	if m.focusedInput < len(m.inputs) {
		m.inputs[m.focusedInput].Blur()
	}
	m.focusedInput = (m.focusedInput + 1) % 7 // 7 fields including checkbox
	if m.focusedInput < len(m.inputs) {
		m.inputs[m.focusedInput].Focus()
	}
}

// prevInput moves focus to the previous input field
func (m *Model) prevInput() {
	if m.focusedInput < len(m.inputs) {
		m.inputs[m.focusedInput].Blur()
	}
	m.focusedInput = (m.focusedInput - 1 + 7) % 7 // 7 fields including checkbox
	if m.focusedInput < len(m.inputs) {
		m.inputs[m.focusedInput].Focus()
	}
}

// validateAndSaveServer validates the form and saves the server
func (m *Model) validateAndSaveServer() error {
	// Get form values
	name := strings.TrimSpace(m.inputs[0].Value())
	host := strings.TrimSpace(m.inputs[1].Value())
	portStr := strings.TrimSpace(m.inputs[2].Value())
	user := strings.TrimSpace(m.inputs[3].Value())
	keyPath := strings.TrimSpace(m.inputs[4].Value())
	password := strings.TrimSpace(m.inputs[5].Value())
	
	// Validate required fields
	if name == "" {
		return fmt.Errorf("server name is required")
	}
	
	if host == "" {
		return fmt.Errorf("host is required")
	}
	
	if user == "" {
		return fmt.Errorf("username is required")
	}
	
	// Validate that at least one authentication method is provided
	if keyPath == "" && password == "" {
		return fmt.Errorf("either SSH key path or password must be provided")
	}
	
	// Set default port if empty
	if portStr == "" {
		portStr = "22"
	}
	
	// Parse and validate port
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return fmt.Errorf("invalid port number: %s", portStr)
	}
	
	if port <= 0 || port > 65535 {
		return fmt.Errorf("port must be between 1 and 65535")
	}
	
	// Check for duplicate server names
	for _, existing := range m.servers {
		if existing.Name == name {
			return fmt.Errorf("server with name '%s' already exists", name)
		}
	}
	
	// Create server configuration
	server := config.Server{
		Name:    name,
		Host:    host,
		Port:    port,
		User:    user,
		KeyPath: keyPath,
	}
	
	// Set password with encryption if provided
	if password != "" {
		if err := server.SetPassword(password, m.savePassword); err != nil {
			return fmt.Errorf("failed to set password: %w", err)
		}
	}
	
	// Add server to configuration
	if err := m.config.AddServer(server); err != nil {
		return err
	}
	
	// Save configuration if config manager is available
	if m.configManager != nil {
		if err := m.configManager.Save(m.config); err != nil {
			return fmt.Errorf("failed to save configuration: %w", err)
		}
	}
	
	// Update servers list
	m.servers = m.config.Servers
	m.filteredServers = m.servers
	
	return nil
}

// SetConfigManager sets the config manager for the model
func (m *Model) SetConfigManager(configManager ConfigManager) {
	m.configManager = configManager
}

// ConfigManager interface for dependency injection
type ConfigManager interface {
	Save(config *config.Config) error
	Load() (*config.Config, error)
}

// EnterAddMode is a public wrapper for enterAddMode (for testing)
func (m *Model) EnterAddMode() {
	m.enterAddMode()
}

// enterEditMode switches to edit mode and pre-fills form with server data
func (m *Model) enterEditMode(server config.Server) {
	m.mode = EditMode
	m.editingServerName = server.Name
	m.focusedInput = 0
	m.savePassword = server.SavePassword
	
	// Pre-fill form with existing server data
	m.inputs[0].SetValue(server.Name)
	m.inputs[1].SetValue(server.Host)
	m.inputs[2].SetValue(fmt.Sprintf("%d", server.Port))
	m.inputs[3].SetValue(server.User)
	m.inputs[4].SetValue(server.KeyPath)
	
	// For password, show placeholder if encrypted password exists
	if server.HasPassword() {
		m.inputs[5].SetValue("") // Don't pre-fill encrypted password
		m.inputs[5].Placeholder = "Password (leave empty to keep current password)"
	} else {
		m.inputs[5].SetValue("")
		m.inputs[5].Placeholder = "Password (optional - leave empty for key auth)"
	}
	
	// Set focus to first input
	m.inputs[0].Focus()
	for i := 1; i < len(m.inputs); i++ {
		m.inputs[i].Blur()
	}
	m.err = nil
	m.message = ""
}

// enterDeleteConfirmMode switches to delete confirmation mode
func (m *Model) enterDeleteConfirmMode(serverName string) {
	m.mode = DeleteConfirmMode
	m.deleteServerName = serverName
	m.err = nil
	m.message = ""
}

// validateAndUpdateServer validates the form and updates the existing server
func (m *Model) validateAndUpdateServer() error {
	// Get form values
	name := strings.TrimSpace(m.inputs[0].Value())
	host := strings.TrimSpace(m.inputs[1].Value())
	portStr := strings.TrimSpace(m.inputs[2].Value())
	user := strings.TrimSpace(m.inputs[3].Value())
	keyPath := strings.TrimSpace(m.inputs[4].Value())
	password := strings.TrimSpace(m.inputs[5].Value())
	
	// Validate required fields
	if name == "" {
		return fmt.Errorf("server name is required")
	}
	
	if host == "" {
		return fmt.Errorf("host is required")
	}
	
	if user == "" {
		return fmt.Errorf("username is required")
	}
	
	// Validate that at least one authentication method is provided
	if keyPath == "" && password == "" {
		return fmt.Errorf("either SSH key path or password must be provided")
	}
	
	// Set default port if empty
	if portStr == "" {
		portStr = "22"
	}
	
	// Parse and validate port
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return fmt.Errorf("invalid port number: %s", portStr)
	}
	
	if port <= 0 || port > 65535 {
		return fmt.Errorf("port must be between 1 and 65535")
	}
	
	// Check for duplicate server names (only if name changed)
	if name != m.editingServerName {
		for _, existing := range m.servers {
			if existing.Name == name {
				return fmt.Errorf("server with name '%s' already exists", name)
			}
		}
	}
	
	// Create updated server configuration
	updatedServer := config.Server{
		Name:    name,
		Host:    host,
		Port:    port,
		User:    user,
		KeyPath: keyPath,
	}
	
	// Set password with encryption if provided
	if password != "" {
		if err := updatedServer.SetPassword(password, m.savePassword); err != nil {
			return fmt.Errorf("failed to set password: %w", err)
		}
	}
	
	// Update server in configuration
	if err := m.config.UpdateServer(m.editingServerName, updatedServer); err != nil {
		return err
	}
	
	// Save configuration if config manager is available
	if m.configManager != nil {
		if err := m.configManager.Save(m.config); err != nil {
			return fmt.Errorf("failed to save configuration: %w", err)
		}
	}
	
	// Update servers list
	m.servers = m.config.Servers
	m.filteredServers = m.servers
	
	return nil
}

// deleteServer removes the specified server from configuration
func (m *Model) deleteServer(serverName string) error {
	// Remove server from configuration
	if err := m.config.RemoveServer(serverName); err != nil {
		return err
	}
	
	// Save configuration if config manager is available
	if m.configManager != nil {
		if err := m.configManager.Save(m.config); err != nil {
			return fmt.Errorf("failed to save configuration: %w", err)
		}
	}
	
	// Update servers list
	m.servers = m.config.Servers
	m.filteredServers = m.servers
	
	// Adjust cursor if necessary
	if m.cursor >= len(m.servers) && len(m.servers) > 0 {
		m.cursor = len(m.servers) - 1
	} else if len(m.servers) == 0 {
		m.cursor = 0
	}
	
	return nil
}

// EnterEditMode is a public wrapper for enterEditMode (for testing)
func (m *Model) EnterEditMode(server config.Server) {
	m.enterEditMode(server)
}

// ValidateAndUpdateServer is a public wrapper for validateAndUpdateServer (for testing)
func (m *Model) ValidateAndUpdateServer() error {
	return m.validateAndUpdateServer()
}

// DeleteServer is a public wrapper for deleteServer (for testing)
func (m *Model) DeleteServer(serverName string) error {
	return m.deleteServer(serverName)
}

// SetFormValue sets a form input value (for testing)
func (m *Model) SetFormValue(index int, value string) {
	if index >= 0 && index < len(m.inputs) {
		m.inputs[index].SetValue(value)
	}
}

// ValidateAndSaveServer is a public wrapper for validateAndSaveServer (for testing)
func (m *Model) ValidateAndSaveServer() error {
	return m.validateAndSaveServer()
}

// GetConfig returns the model's config (for testing)
func (m *Model) GetConfig() *config.Config {
	return m.config
}

// GetPendingSSHServer returns the pending SSH server (for external SSH launch)
func (m *Model) GetPendingSSHServer() *config.Server {
	return m.pendingSSHServer
}