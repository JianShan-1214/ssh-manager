package tui

import (
	"ssh-manager/internal/config"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestNewModel(t *testing.T) {
	model := NewModel()
	
	if model == nil {
		t.Fatal("NewModel() returned nil")
	}
	
	if model.mode != ListMode {
		t.Errorf("Expected initial mode to be ListMode, got %v", model.mode)
	}
	
	if model.cursor != 0 {
		t.Errorf("Expected initial cursor to be 0, got %d", model.cursor)
	}
}

func TestLoadServers(t *testing.T) {
	model := NewModel()
	
	servers := []config.Server{
		{
			Name: "test-server-1",
			Host: "test1.example.com",
			Port: 22,
			User: "user1",
			KeyPath: "~/.ssh/id_rsa",
		},
		{
			Name: "test-server-2",
			Host: "test2.example.com",
			Port: 2222,
			User: "user2",
			KeyPath: "~/.ssh/id_ed25519",
		},
	}
	
	model.LoadServers(servers)
	
	if len(model.servers) != 2 {
		t.Errorf("Expected 2 servers, got %d", len(model.servers))
	}
	
	if len(model.filteredServers) != 2 {
		t.Errorf("Expected 2 filtered servers, got %d", len(model.filteredServers))
	}
	
	if model.servers[0].Name != "test-server-1" {
		t.Errorf("Expected first server name to be 'test-server-1', got '%s'", model.servers[0].Name)
	}
}

func TestGetSelectedServer(t *testing.T) {
	model := NewModel()
	
	// Test with no servers
	selected := model.GetSelectedServer()
	if selected != nil {
		t.Error("Expected nil when no servers are loaded")
	}
	
	// Test with servers
	servers := []config.Server{
		{
			Name: "test-server",
			Host: "test.example.com",
			Port: 22,
			User: "user",
			KeyPath: "~/.ssh/id_rsa",
		},
	}
	
	model.LoadServers(servers)
	selected = model.GetSelectedServer()
	
	if selected == nil {
		t.Fatal("Expected selected server, got nil")
	}
	
	if selected.Name != "test-server" {
		t.Errorf("Expected selected server name to be 'test-server', got '%s'", selected.Name)
	}
}

func TestKeyboardNavigation(t *testing.T) {
	model := NewModel()
	
	servers := []config.Server{
		{Name: "server1", Host: "host1", Port: 22, User: "user1"},
		{Name: "server2", Host: "host2", Port: 22, User: "user2"},
		{Name: "server3", Host: "host3", Port: 22, User: "user3"},
	}
	
	model.LoadServers(servers)
	
	// Test down navigation
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}}
	updatedModel, _ := model.Update(msg)
	if m, ok := updatedModel.(Model); ok {
		*model = m
	}
	
	if model.cursor != 1 {
		t.Errorf("Expected cursor to be 1 after down navigation, got %d", model.cursor)
	}
	
	// Test up navigation
	msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}}
	updatedModel, _ = model.Update(msg)
	if m, ok := updatedModel.(Model); ok {
		*model = m
	}
	
	if model.cursor != 0 {
		t.Errorf("Expected cursor to be 0 after up navigation, got %d", model.cursor)
	}
}

func TestSearchMode(t *testing.T) {
	model := NewModel()
	
	servers := []config.Server{
		{Name: "production-server", Host: "prod.example.com", Port: 22, User: "admin"},
		{Name: "development-server", Host: "dev.example.com", Port: 22, User: "dev"},
		{Name: "staging-server", Host: "staging.example.com", Port: 22, User: "stage"},
	}
	
	model.LoadServers(servers)
	
	// Enter search mode
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}}
	updatedModel, _ := model.Update(msg)
	if m, ok := updatedModel.(Model); ok {
		*model = m
	}
	
	if model.mode != SearchMode {
		t.Errorf("Expected mode to be SearchMode, got %v", model.mode)
	}
	
	// Type search query
	msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}}
	updatedModel, _ = model.Update(msg)
	if m, ok := updatedModel.(Model); ok {
		*model = m
	}
	
	msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}}
	updatedModel, _ = model.Update(msg)
	if m, ok := updatedModel.(Model); ok {
		*model = m
	}
	
	msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}}
	updatedModel, _ = model.Update(msg)
	if m, ok := updatedModel.(Model); ok {
		*model = m
	}
	
	if model.searchQuery != "pro" {
		t.Errorf("Expected search query to be 'pro', got '%s'", model.searchQuery)
	}
	
	if len(model.filteredServers) != 1 {
		t.Errorf("Expected 1 filtered server, got %d", len(model.filteredServers))
	}
	
	if model.filteredServers[0].Name != "production-server" {
		t.Errorf("Expected filtered server to be 'production-server', got '%s'", model.filteredServers[0].Name)
	}
}

func TestViewRendering(t *testing.T) {
	model := NewModel()
	model.width = 80
	model.height = 24
	
	servers := []config.Server{
		{Name: "test-server", Host: "test.example.com", Port: 22, User: "user"},
	}
	
	model.LoadServers(servers)
	
	// Test list view
	view := model.View()
	if view == "" {
		t.Error("Expected non-empty view")
	}
	
	// Test search view
	model.mode = SearchMode
	searchView := model.View()
	if searchView == "" {
		t.Error("Expected non-empty search view")
	}
}

// MockConfigManager for testing
type MockConfigManager struct {
	config *config.Config
}

func (m *MockConfigManager) Save(config *config.Config) error {
	m.config = config
	return nil
}

func (m *MockConfigManager) Load() (*config.Config, error) {
	return m.config, nil
}

func TestAddServerFunctionality(t *testing.T) {
	model := NewModel()
	
	// Set up a mock config manager
	mockConfigManager := &MockConfigManager{
		config: &config.Config{Servers: []config.Server{}},
	}
	model.SetConfigManager(mockConfigManager)
	model.config = mockConfigManager.config
	
	// Test entering add mode
	model.EnterAddMode()
	if model.mode != AddMode {
		t.Error("Model should be in AddMode after calling EnterAddMode")
	}
	
	// Test add view rendering
	view := model.View()
	if len(view) == 0 {
		t.Error("Add view should not be empty")
	}
	
	// Test form validation - empty fields
	err := model.ValidateAndSaveServer()
	if err == nil {
		t.Error("Validation should fail with empty fields")
	}
	
	// Test form with valid data
	model.SetFormValue(0, "test-server")    // Name
	model.SetFormValue(1, "192.168.1.100") // Host
	model.SetFormValue(2, "22")             // Port
	model.SetFormValue(3, "admin")          // User
	model.SetFormValue(4, "~/.ssh/id_rsa")  // Key path
	
	err = model.ValidateAndSaveServer()
	if err != nil {
		t.Errorf("Validation should succeed with valid data: %v", err)
	}
	
	// Check that server was added
	if len(model.config.Servers) != 1 {
		t.Errorf("Expected 1 server, got %d", len(model.config.Servers))
	}
	
	server := model.config.Servers[0]
	if server.Name != "test-server" {
		t.Errorf("Expected server name 'test-server', got '%s'", server.Name)
	}
	if server.Host != "192.168.1.100" {
		t.Errorf("Expected host '192.168.1.100', got '%s'", server.Host)
	}
	if server.Port != 22 {
		t.Errorf("Expected port 22, got %d", server.Port)
	}
	if server.User != "admin" {
		t.Errorf("Expected user 'admin', got '%s'", server.User)
	}
	if server.KeyPath != "~/.ssh/id_rsa" {
		t.Errorf("Expected key path '~/.ssh/id_rsa', got '%s'", server.KeyPath)
	}
}

func TestAddServerValidation(t *testing.T) {
	model := NewModel()
	
	// Set up a mock config manager
	mockConfigManager := &MockConfigManager{
		config: &config.Config{Servers: []config.Server{}},
	}
	model.SetConfigManager(mockConfigManager)
	model.config = mockConfigManager.config
	
	model.EnterAddMode()
	
	tests := []struct {
		name     string
		formData map[int]string
		wantErr  bool
		errMsg   string
	}{
		{
			name: "valid server with key",
			formData: map[int]string{
				0: "prod-server",
				1: "prod.example.com",
				2: "22",
				3: "ubuntu",
				4: "~/.ssh/id_rsa",
				5: "",
			},
			wantErr: false,
		},
		{
			name: "valid server with password",
			formData: map[int]string{
				0: "dev-server",
				1: "dev.example.com",
				2: "2222",
				3: "developer",
				4: "",
				5: "password123",
			},
			wantErr: false,
		},
		{
			name: "empty name",
			formData: map[int]string{
				0: "",
				1: "example.com",
				2: "22",
				3: "user",
				4: "~/.ssh/id_rsa",
				5: "",
			},
			wantErr: true,
			errMsg:  "server name is required",
		},
		{
			name: "empty host",
			formData: map[int]string{
				0: "test-server",
				1: "",
				2: "22",
				3: "user",
				4: "~/.ssh/id_rsa",
				5: "",
			},
			wantErr: true,
			errMsg:  "host is required",
		},
		{
			name: "invalid port",
			formData: map[int]string{
				0: "test-server",
				1: "example.com",
				2: "99999",
				3: "user",
				4: "~/.ssh/id_rsa",
				5: "",
			},
			wantErr: true,
			errMsg:  "port must be between 1 and 65535",
		},
		{
			name: "empty user",
			formData: map[int]string{
				0: "test-server",
				1: "example.com",
				2: "22",
				3: "",
				4: "~/.ssh/id_rsa",
				5: "",
			},
			wantErr: true,
			errMsg:  "username is required",
		},
		{
			name: "no authentication method",
			formData: map[int]string{
				0: "test-server",
				1: "example.com",
				2: "22",
				3: "user",
				4: "",
				5: "",
			},
			wantErr: true,
			errMsg:  "either SSH key path or password must be provided",
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clear form and set test data
			model.clearForm()
			for index, value := range tt.formData {
				model.SetFormValue(index, value)
			}
			
			err := model.ValidateAndSaveServer()
			
			if tt.wantErr {
				if err == nil {
					t.Errorf("Expected error but got none")
				} else if !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("Expected error message to contain '%s', got '%s'", tt.errMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
			}
		})
	}
}

func TestAddServerDuplicateNames(t *testing.T) {
	model := NewModel()
	
	// Set up a mock config manager with existing server
	existingServer := config.Server{
		Name: "existing-server",
		Host: "existing.com",
		Port: 22,
		User: "user",
		KeyPath: "~/.ssh/id_rsa",
	}
	
	mockConfigManager := &MockConfigManager{
		config: &config.Config{Servers: []config.Server{existingServer}},
	}
	model.SetConfigManager(mockConfigManager)
	model.config = mockConfigManager.config
	model.LoadServers(model.config.Servers)
	
	model.EnterAddMode()
	
	// Try to add server with duplicate name
	model.SetFormValue(0, "existing-server")
	model.SetFormValue(1, "new.example.com")
	model.SetFormValue(2, "22")
	model.SetFormValue(3, "admin")
	model.SetFormValue(4, "~/.ssh/id_rsa")
	
	err := model.ValidateAndSaveServer()
	if err == nil {
		t.Error("Expected error for duplicate server name")
	}
	
	if !strings.Contains(err.Error(), "already exists") {
		t.Errorf("Expected error message about duplicate name, got: %v", err)
	}
}

func TestAddModeKeyHandling(t *testing.T) {
	model := NewModel()
	
	// Set up a mock config manager
	mockConfigManager := &MockConfigManager{
		config: &config.Config{Servers: []config.Server{}},
	}
	model.SetConfigManager(mockConfigManager)
	model.config = mockConfigManager.config
	
	model.EnterAddMode()
	
	// Test Tab navigation
	initialFocus := model.focusedInput
	msg := tea.KeyMsg{Type: tea.KeyTab}
	updatedModel, _ := model.Update(msg)
	if m, ok := updatedModel.(Model); ok {
		*model = m
	}
	
	if model.focusedInput != (initialFocus+1)%len(model.inputs) {
		t.Errorf("Tab should move to next input field")
	}
	
	// Test Escape to cancel
	msg = tea.KeyMsg{Type: tea.KeyEsc}
	updatedModel, _ = model.Update(msg)
	if m, ok := updatedModel.(Model); ok {
		*model = m
	}
	
	if model.mode != ListMode {
		t.Error("Escape should return to ListMode")
	}
}

func TestEditServerFunctionality(t *testing.T) {
	model := NewModel()
	
	// Set up a mock config manager
	mockConfigManager := &MockConfigManager{
		config: &config.Config{Servers: []config.Server{}},
	}
	model.SetConfigManager(mockConfigManager)
	model.config = mockConfigManager.config
	
	// Add a test server first
	testServer := config.Server{
		Name:    "test-server",
		Host:    "example.com",
		Port:    22,
		User:    "testuser",
		KeyPath: "~/.ssh/id_rsa",
	}
	
	err := model.config.AddServer(testServer)
	if err != nil {
		t.Fatalf("Failed to add test server: %v", err)
	}
	model.LoadServers(model.config.Servers)
	
	// Enter edit mode
	model.EnterEditMode(testServer)
	if model.mode != EditMode {
		t.Errorf("Expected EditMode, got %v", model.mode)
	}
	if model.editingServerName != "test-server" {
		t.Errorf("Expected editingServerName to be 'test-server', got '%s'", model.editingServerName)
	}
	
	// Check that form is pre-filled
	if model.inputs[0].Value() != "test-server" {
		t.Errorf("Expected name field to be 'test-server', got '%s'", model.inputs[0].Value())
	}
	if model.inputs[1].Value() != "example.com" {
		t.Errorf("Expected host field to be 'example.com', got '%s'", model.inputs[1].Value())
	}
	if model.inputs[2].Value() != "22" {
		t.Errorf("Expected port field to be '22', got '%s'", model.inputs[2].Value())
	}
	if model.inputs[3].Value() != "testuser" {
		t.Errorf("Expected user field to be 'testuser', got '%s'", model.inputs[3].Value())
	}
	if model.inputs[4].Value() != "~/.ssh/id_rsa" {
		t.Errorf("Expected keypath field to be '~/.ssh/id_rsa', got '%s'", model.inputs[4].Value())
	}
}

func TestEditServerValidation(t *testing.T) {
	model := NewModel()
	
	// Set up a mock config manager
	mockConfigManager := &MockConfigManager{
		config: &config.Config{Servers: []config.Server{}},
	}
	model.SetConfigManager(mockConfigManager)
	model.config = mockConfigManager.config
	
	// Add a test server first
	testServer := config.Server{
		Name:    "test-server",
		Host:    "example.com",
		Port:    22,
		User:    "testuser",
		KeyPath: "~/.ssh/id_rsa",
	}
	
	err := model.config.AddServer(testServer)
	if err != nil {
		t.Fatalf("Failed to add test server: %v", err)
	}
	model.LoadServers(model.config.Servers)
	
	tests := []struct {
		name        string
		serverName  string
		host        string
		port        string
		user        string
		keyPath     string
		expectError bool
		errorMsg    string
	}{
		{
			name:        "valid update",
			serverName:  "updated-server",
			host:        "updated.example.com",
			port:        "2222",
			user:        "updateduser",
			keyPath:     "~/.ssh/id_ed25519",
			expectError: false,
		},
		{
			name:        "empty name",
			serverName:  "",
			host:        "example.com",
			port:        "22",
			user:        "testuser",
			keyPath:     "~/.ssh/id_rsa",
			expectError: true,
			errorMsg:    "server name is required",
		},
		{
			name:        "empty host",
			serverName:  "test-server",
			host:        "",
			port:        "22",
			user:        "testuser",
			keyPath:     "~/.ssh/id_rsa",
			expectError: true,
			errorMsg:    "host is required",
		},
		{
			name:        "invalid port",
			serverName:  "test-server",
			host:        "example.com",
			port:        "invalid",
			user:        "testuser",
			keyPath:     "~/.ssh/id_rsa",
			expectError: true,
			errorMsg:    "invalid port number",
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset to original server for each test
			model.config = &config.Config{}
			model.config.AddServer(testServer)
			model.LoadServers(model.config.Servers)
			
			// Enter edit mode
			model.EnterEditMode(testServer)
			
			// Set form values
			model.SetFormValue(0, tt.serverName)
			model.SetFormValue(1, tt.host)
			model.SetFormValue(2, tt.port)
			model.SetFormValue(3, tt.user)
			model.SetFormValue(4, tt.keyPath)
			
			// Validate and update
			err := model.ValidateAndUpdateServer()
			
			if tt.expectError {
				if err == nil {
					t.Error("Expected error but got none")
				} else if !strings.Contains(err.Error(), tt.errorMsg) {
					t.Errorf("Expected error message to contain '%s', got '%s'", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				} else {
					// Check that server was updated
					updatedServer, err := model.config.FindServer(tt.serverName)
					if err != nil {
						t.Errorf("Failed to find updated server: %v", err)
					} else {
						if updatedServer.Name != tt.serverName {
							t.Errorf("Expected server name '%s', got '%s'", tt.serverName, updatedServer.Name)
						}
						if updatedServer.Host != tt.host {
							t.Errorf("Expected server host '%s', got '%s'", tt.host, updatedServer.Host)
						}
					}
				}
			}
		})
	}
}

func TestDeleteServerFunctionality(t *testing.T) {
	model := NewModel()
	
	// Set up a mock config manager
	mockConfigManager := &MockConfigManager{
		config: &config.Config{Servers: []config.Server{}},
	}
	model.SetConfigManager(mockConfigManager)
	model.config = mockConfigManager.config
	
	// Add test servers
	testServers := []config.Server{
		{Name: "server1", Host: "host1.com", Port: 22, User: "user1"},
		{Name: "server2", Host: "host2.com", Port: 22, User: "user2"},
		{Name: "server3", Host: "host3.com", Port: 22, User: "user3"},
	}
	
	for _, server := range testServers {
		err := model.config.AddServer(server)
		if err != nil {
			t.Fatalf("Failed to add test server: %v", err)
		}
	}
	model.LoadServers(model.config.Servers)
	
	// Test deleting middle server
	err := model.DeleteServer("server2")
	if err != nil {
		t.Errorf("Failed to delete server: %v", err)
	}
	
	// Check that server was removed
	_, err = model.config.FindServer("server2")
	if err == nil {
		t.Error("Expected error when finding deleted server")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("Expected 'not found' error, got: %v", err)
	}
	
	// Check that other servers still exist
	_, err = model.config.FindServer("server1")
	if err != nil {
		t.Errorf("Server1 should still exist: %v", err)
	}
	_, err = model.config.FindServer("server3")
	if err != nil {
		t.Errorf("Server3 should still exist: %v", err)
	}
	
	// Check servers list was updated
	if len(model.servers) != 2 {
		t.Errorf("Expected 2 servers after deletion, got %d", len(model.servers))
	}
}

func TestDeleteConfirmMode(t *testing.T) {
	model := NewModel()
	
	// Set up a mock config manager
	mockConfigManager := &MockConfigManager{
		config: &config.Config{Servers: []config.Server{}},
	}
	model.SetConfigManager(mockConfigManager)
	model.config = mockConfigManager.config
	
	// Add a test server
	testServer := config.Server{
		Name: "test-server",
		Host: "example.com",
		Port: 22,
		User: "testuser",
	}
	
	err := model.config.AddServer(testServer)
	if err != nil {
		t.Fatalf("Failed to add test server: %v", err)
	}
	model.LoadServers(model.config.Servers)
	
	// Enter delete confirm mode
	model.enterDeleteConfirmMode("test-server")
	if model.mode != DeleteConfirmMode {
		t.Errorf("Expected DeleteConfirmMode, got %v", model.mode)
	}
	if model.deleteServerName != "test-server" {
		t.Errorf("Expected deleteServerName to be 'test-server', got '%s'", model.deleteServerName)
	}
}

func TestEditModeKeyHandling(t *testing.T) {
	model := NewModel()
	
	// Set up a mock config manager
	mockConfigManager := &MockConfigManager{
		config: &config.Config{Servers: []config.Server{}},
	}
	model.SetConfigManager(mockConfigManager)
	model.config = mockConfigManager.config
	
	// Add a test server
	testServer := config.Server{
		Name: "test-server",
		Host: "example.com",
		Port: 22,
		User: "testuser",
	}
	
	err := model.config.AddServer(testServer)
	if err != nil {
		t.Fatalf("Failed to add test server: %v", err)
	}
	model.LoadServers(model.config.Servers)
	
	// Enter edit mode
	model.EnterEditMode(testServer)
	if model.mode != EditMode {
		t.Errorf("Expected EditMode, got %v", model.mode)
	}
	
	// Test Escape key cancels edit mode
	msg := tea.KeyMsg{Type: tea.KeyEsc}
	updatedModel, _ := model.Update(msg)
	if m, ok := updatedModel.(Model); ok {
		*model = m
	}
	
	if model.mode != ListMode {
		t.Error("Escape should return to ListMode")
	}
	if model.editingServerName != "" {
		t.Errorf("Expected editingServerName to be empty after cancel, got '%s'", model.editingServerName)
	}
}

func TestDeleteConfirmModeKeyHandling(t *testing.T) {
	model := NewModel()
	
	// Set up a mock config manager
	mockConfigManager := &MockConfigManager{
		config: &config.Config{Servers: []config.Server{}},
	}
	model.SetConfigManager(mockConfigManager)
	model.config = mockConfigManager.config
	
	// Add a test server
	testServer := config.Server{
		Name: "test-server",
		Host: "example.com",
		Port: 22,
		User: "testuser",
	}
	
	err := model.config.AddServer(testServer)
	if err != nil {
		t.Fatalf("Failed to add test server: %v", err)
	}
	model.LoadServers(model.config.Servers)
	
	// Enter delete confirm mode
	model.enterDeleteConfirmMode("test-server")
	if model.mode != DeleteConfirmMode {
		t.Errorf("Expected DeleteConfirmMode, got %v", model.mode)
	}
	
	// Test Escape key cancels delete
	msg := tea.KeyMsg{Type: tea.KeyEsc}
	updatedModel, _ := model.Update(msg)
	if m, ok := updatedModel.(Model); ok {
		*model = m
	}
	
	if model.mode != ListMode {
		t.Error("Escape should return to ListMode")
	}
	if model.deleteServerName != "" {
		t.Errorf("Expected deleteServerName to be empty after cancel, got '%s'", model.deleteServerName)
	}
	
	// Server should still exist
	_, err = model.config.FindServer("test-server")
	if err != nil {
		t.Errorf("Server should still exist after cancel: %v", err)
	}
}

func TestSearchFunctionality(t *testing.T) {
	model := NewModel()
	
	// Set up test servers
	servers := []config.Server{
		{Name: "production-web", Host: "prod.example.com", Port: 22, User: "admin"},
		{Name: "staging-api", Host: "staging.example.com", Port: 22, User: "deploy"},
		{Name: "dev-database", Host: "dev.db.local", Port: 22, User: "developer"},
		{Name: "backup-server", Host: "backup.example.com", Port: 2222, User: "backup"},
	}
	
	model.LoadServers(servers)
	
	// Test entering search mode with '/'
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}}
	updatedModel, _ := model.Update(msg)
	if m, ok := updatedModel.(Model); ok {
		*model = m
	}
	
	if model.mode != SearchMode {
		t.Errorf("Expected SearchMode after '/', got %v", model.mode)
	}
	
	if model.searchQuery != "" {
		t.Errorf("Expected empty search query initially, got '%s'", model.searchQuery)
	}
	
	// Test entering search mode with Ctrl+F
	model.mode = ListMode
	msg = tea.KeyMsg{Type: tea.KeyCtrlF}
	updatedModel, _ = model.Update(msg)
	if m, ok := updatedModel.(Model); ok {
		*model = m
	}
	
	if model.mode != SearchMode {
		t.Errorf("Expected SearchMode after Ctrl+F, got %v", model.mode)
	}
}

func TestSearchFiltering(t *testing.T) {
	model := NewModel()
	
	// Set up test servers
	servers := []config.Server{
		{Name: "production-web", Host: "prod.example.com", Port: 22, User: "admin"},
		{Name: "staging-api", Host: "staging.example.com", Port: 22, User: "deploy"},
		{Name: "dev-database", Host: "dev.db.local", Port: 22, User: "developer"},
		{Name: "backup-server", Host: "backup.example.com", Port: 2222, User: "backup"},
	}
	
	model.LoadServers(servers)
	model.mode = SearchMode
	
	tests := []struct {
		name           string
		searchQuery    string
		expectedCount  int
		expectedNames  []string
	}{
		{
			name:          "search by name prefix",
			searchQuery:   "prod",
			expectedCount: 1,
			expectedNames: []string{"production-web"},
		},
		{
			name:          "search by host",
			searchQuery:   "local",
			expectedCount: 1,
			expectedNames: []string{"dev-database"},
		},
		{
			name:          "search by user",
			searchQuery:   "backup",
			expectedCount: 1,
			expectedNames: []string{"backup-server"},
		},
		{
			name:          "multi-word search",
			searchQuery:   "staging api",
			expectedCount: 1,
			expectedNames: []string{"staging-api"},
		},
		{
			name:          "case insensitive search",
			searchQuery:   "PROD",
			expectedCount: 1,
			expectedNames: []string{"production-web"},
		},
		{
			name:          "search by port",
			searchQuery:   "2222",
			expectedCount: 1,
			expectedNames: []string{"backup-server"},
		},
		{
			name:          "partial match",
			searchQuery:   "example",
			expectedCount: 3,
			expectedNames: []string{"production-web", "staging-api", "backup-server"},
		},
		{
			name:          "no matches",
			searchQuery:   "nonexistent",
			expectedCount: 0,
			expectedNames: []string{},
		},
		{
			name:          "empty search",
			searchQuery:   "",
			expectedCount: 4,
			expectedNames: []string{"production-web", "staging-api", "dev-database", "backup-server"},
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			model.searchQuery = tt.searchQuery
			model.filterServers()
			
			if len(model.filteredServers) != tt.expectedCount {
				t.Errorf("Expected %d filtered servers for query '%s', got %d", 
					tt.expectedCount, tt.searchQuery, len(model.filteredServers))
			}
			
			// Check that expected servers are in results
			for _, expectedName := range tt.expectedNames {
				found := false
				for _, server := range model.filteredServers {
					if server.Name == expectedName {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("Expected server '%s' in filtered results for query '%s'", 
						expectedName, tt.searchQuery)
				}
			}
		})
	}
}

func TestSearchModeKeyHandling(t *testing.T) {
	model := NewModel()
	
	// Set up test servers
	servers := []config.Server{
		{Name: "server1", Host: "host1.com", Port: 22, User: "user1"},
		{Name: "server2", Host: "host2.com", Port: 22, User: "user2"},
	}
	
	model.LoadServers(servers)
	model.mode = SearchMode
	model.searchQuery = ""
	
	// Test adding characters to search
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}}
	updatedModel, _ := model.Update(msg)
	if m, ok := updatedModel.(Model); ok {
		*model = m
	}
	
	if model.searchQuery != "s" {
		t.Errorf("Expected search query to be 's', got '%s'", model.searchQuery)
	}
	
	// Test adding more characters
	msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'e'}}
	updatedModel, _ = model.Update(msg)
	if m, ok := updatedModel.(Model); ok {
		*model = m
	}
	
	if model.searchQuery != "se" {
		t.Errorf("Expected search query to be 'se', got '%s'", model.searchQuery)
	}
	
	// Test backspace
	msg = tea.KeyMsg{Type: tea.KeyBackspace}
	updatedModel, _ = model.Update(msg)
	if m, ok := updatedModel.(Model); ok {
		*model = m
	}
	
	if model.searchQuery != "s" {
		t.Errorf("Expected search query to be 's' after backspace, got '%s'", model.searchQuery)
	}
	
	// Test Ctrl+U (clear search)
	model.searchQuery = "test"
	msg = tea.KeyMsg{Type: tea.KeyCtrlU}
	updatedModel, _ = model.Update(msg)
	if m, ok := updatedModel.(Model); ok {
		*model = m
	}
	
	if model.searchQuery != "" {
		t.Errorf("Expected search query to be empty after Ctrl+U, got '%s'", model.searchQuery)
	}
	
	// Test Esc (exit search mode)
	model.mode = SearchMode
	model.searchQuery = "test"
	msg = tea.KeyMsg{Type: tea.KeyEsc}
	updatedModel, _ = model.Update(msg)
	if m, ok := updatedModel.(Model); ok {
		*model = m
	}
	
	if model.mode != ListMode {
		t.Errorf("Expected mode to be ListMode after Esc, got %v", model.mode)
	}
	
	if model.searchQuery != "" {
		t.Errorf("Expected search query to be cleared after Esc, got '%s'", model.searchQuery)
	}
}

func TestSearchModeNavigation(t *testing.T) {
	model := NewModel()
	
	// Set up test servers
	servers := []config.Server{
		{Name: "server1", Host: "host1.com", Port: 22, User: "user1"},
		{Name: "server2", Host: "host2.com", Port: 22, User: "user2"},
		{Name: "server3", Host: "host3.com", Port: 22, User: "user3"},
	}
	
	model.LoadServers(servers)
	model.mode = SearchMode
	model.searchQuery = "server"
	model.filterServers()
	model.cursor = 0
	
	// Test down navigation
	msg := tea.KeyMsg{Type: tea.KeyDown}
	updatedModel, _ := model.Update(msg)
	if m, ok := updatedModel.(Model); ok {
		*model = m
	}
	
	if model.cursor != 1 {
		t.Errorf("Expected cursor to be 1 after down navigation, got %d", model.cursor)
	}
	
	// Test up navigation
	msg = tea.KeyMsg{Type: tea.KeyUp}
	updatedModel, _ = model.Update(msg)
	if m, ok := updatedModel.(Model); ok {
		*model = m
	}
	
	if model.cursor != 0 {
		t.Errorf("Expected cursor to be 0 after up navigation, got %d", model.cursor)
	}
	
	// Test navigation with vim keys
	msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}}
	updatedModel, _ = model.Update(msg)
	if m, ok := updatedModel.(Model); ok {
		*model = m
	}
	
	if model.cursor != 1 {
		t.Errorf("Expected cursor to be 1 after 'j' navigation, got %d", model.cursor)
	}
	
	msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}}
	updatedModel, _ = model.Update(msg)
	if m, ok := updatedModel.(Model); ok {
		*model = m
	}
	
	if model.cursor != 0 {
		t.Errorf("Expected cursor to be 0 after 'k' navigation, got %d", model.cursor)
	}
}

func TestSearchModeEnterKey(t *testing.T) {
	model := NewModel()
	
	// Set up test servers
	servers := []config.Server{
		{Name: "server1", Host: "host1.com", Port: 22, User: "user1"},
		{Name: "server2", Host: "host2.com", Port: 22, User: "user2"},
	}
	
	model.LoadServers(servers)
	model.mode = SearchMode
	model.searchQuery = "server1"
	model.filterServers()
	model.cursor = 0
	
	// Test Enter key with search results
	msg := tea.KeyMsg{Type: tea.KeyEnter}
	updatedModel, cmd := model.Update(msg)
	if m, ok := updatedModel.(Model); ok {
		*model = m
	}
	
	// Should exit search mode and attempt to connect
	if model.mode != ListMode {
		t.Errorf("Expected mode to be ListMode after Enter, got %v", model.mode)
	}
	
	// Should have a connection command
	if cmd == nil {
		t.Error("Expected connection command after Enter in search mode")
	}
	
	// Test Enter key with no search results
	model.mode = SearchMode
	model.searchQuery = "nonexistent"
	model.filterServers()
	
	msg = tea.KeyMsg{Type: tea.KeyEnter}
	updatedModel, _ = model.Update(msg)
	if m, ok := updatedModel.(Model); ok {
		*model = m
	}
	
	// Should just exit search mode
	if model.mode != ListMode {
		t.Errorf("Expected mode to be ListMode after Enter with no results, got %v", model.mode)
	}
}

func TestSearchHighlighting(t *testing.T) {
	model := NewModel()
	
	// Set up test server
	servers := []config.Server{
		{Name: "production-server", Host: "prod.example.com", Port: 22, User: "admin"},
	}
	
	model.LoadServers(servers)
	model.mode = SearchMode
	model.searchQuery = "prod"
	
	// Test highlight text function
	highlighted := model.highlightText("production-server", "prod")
	
	// Should contain the search highlight style
	if !strings.Contains(highlighted, "prod") {
		t.Error("Expected highlighted text to contain search query")
	}
	
	// Test with no search query
	model.searchQuery = ""
	highlighted = model.highlightText("production-server", "")
	
	// Should just return styled text without highlighting
	if highlighted == "" {
		t.Error("Expected non-empty highlighted text even with empty query")
	}
	
	// Test with non-matching query
	model.searchQuery = "nonexistent"
	highlighted = model.highlightText("production-server", "nonexistent")
	
	// Should return text without highlighting
	if highlighted == "" {
		t.Error("Expected non-empty text for non-matching query")
	}
}

func TestSearchViewRendering(t *testing.T) {
	model := NewModel()
	model.width = 80
	model.height = 24
	
	// Set up test servers
	servers := []config.Server{
		{Name: "server1", Host: "host1.com", Port: 22, User: "user1"},
		{Name: "server2", Host: "host2.com", Port: 22, User: "user2"},
	}
	
	model.LoadServers(servers)
	model.mode = SearchMode
	
	// Test search view with empty query
	model.searchQuery = ""
	view := model.View()
	
	if view == "" {
		t.Error("Expected non-empty search view")
	}
	
	if !strings.Contains(view, "Search") {
		t.Error("Expected search view to contain 'Search'")
	}
	
	// Test search view with query
	model.searchQuery = "server"
	model.filterServers()
	view = model.View()
	
	if view == "" {
		t.Error("Expected non-empty search view with query")
	}
	
	if !strings.Contains(view, "2 results") {
		t.Error("Expected search view to show results count")
	}
	
	// Test search view with no results
	model.searchQuery = "nonexistent"
	model.filterServers()
	view = model.View()
	
	if view == "" {
		t.Error("Expected non-empty search view with no results")
	}
	
	if !strings.Contains(view, "No servers found") {
		t.Error("Expected search view to show 'No servers found' message")
	}
}