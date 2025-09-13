package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// TestFullWorkflow tests the complete configuration management workflow
func TestFullWorkflow(t *testing.T) {
	// Create temporary directory for testing
	tempDir, err := os.MkdirTemp("", "ssh-manager-integration")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	configPath := filepath.Join(tempDir, "config.json")
	manager := NewFileConfigManager(configPath)

	// Step 1: Load empty configuration (should create default)
	config, err := manager.Load()
	if err != nil {
		t.Fatalf("Failed to load initial config: %v", err)
	}
	if len(config.Servers) != 0 {
		t.Errorf("Expected empty initial config, got %d servers", len(config.Servers))
	}

	// Step 2: Add multiple servers
	servers := []Server{
		{
			Name:    "production",
			Host:    "prod.example.com",
			Port:    22,
			User:    "admin",
			KeyPath: "~/.ssh/prod_key",
		},
		{
			Name:     "development",
			Host:     "dev.example.com",
			Port:     2222,
			User:     "developer",
			Password: "dev_password",
		},
		{
			Name:    "staging",
			Host:    "192.168.1.50",
			Port:    22,
			User:    "staging",
			KeyPath: "~/.ssh/staging_key",
		},
	}

	for _, server := range servers {
		err := manager.AddServer(server)
		if err != nil {
			t.Errorf("Failed to add server %s: %v", server.Name, err)
		}
	}

	// Step 3: Verify all servers were added
	allServers, err := manager.ListServers()
	if err != nil {
		t.Fatalf("Failed to list servers: %v", err)
	}
	if len(allServers) != 3 {
		t.Errorf("Expected 3 servers, got %d", len(allServers))
	}

	// Step 4: Test configuration file format
	configData, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("Failed to read config file: %v", err)
	}

	var savedConfig Config
	err = json.Unmarshal(configData, &savedConfig)
	if err != nil {
		t.Fatalf("Config file is not valid JSON: %v", err)
	}

	// Step 5: Test server retrieval
	prodServer, err := manager.GetServer("production")
	if err != nil {
		t.Errorf("Failed to get production server: %v", err)
	}
	if prodServer.Host != "prod.example.com" {
		t.Errorf("Expected host 'prod.example.com', got '%s'", prodServer.Host)
	}

	// Step 6: Test server update
	updatedProd := *prodServer
	updatedProd.Port = 2222
	err = manager.UpdateServer("production", updatedProd)
	if err != nil {
		t.Errorf("Failed to update production server: %v", err)
	}

	// Verify update
	prodServer, err = manager.GetServer("production")
	if err != nil {
		t.Errorf("Failed to get updated production server: %v", err)
	}
	if prodServer.Port != 2222 {
		t.Errorf("Expected port 2222 after update, got %d", prodServer.Port)
	}

	// Step 7: Test export functionality
	exportPath := filepath.Join(tempDir, "export.json")
	_, err = manager.ExportConfig(exportPath)
	if err != nil {
		t.Errorf("Failed to export config: %v", err)
	}

	// Verify export file
	exportData, err := os.ReadFile(exportPath)
	if err != nil {
		t.Errorf("Failed to read export file: %v", err)
	}

	var exportedConfig Config
	err = json.Unmarshal(exportData, &exportedConfig)
	if err != nil {
		t.Errorf("Export file is not valid JSON: %v", err)
	}
	if len(exportedConfig.Servers) != 3 {
		t.Errorf("Expected 3 servers in export, got %d", len(exportedConfig.Servers))
	}

	// Step 8: Test import functionality
	newConfigPath := filepath.Join(tempDir, "new_config.json")
	newManager := NewFileConfigManager(newConfigPath)

	_, err = newManager.ImportConfig(exportPath, ConflictSkip)
	if err != nil {
		t.Errorf("Failed to import config: %v", err)
	}

	importedServers, err := newManager.ListServers()
	if err != nil {
		t.Errorf("Failed to list imported servers: %v", err)
	}
	if len(importedServers) != 3 {
		t.Errorf("Expected 3 imported servers, got %d", len(importedServers))
	}

	// Step 9: Test server removal
	err = manager.RemoveServer("development")
	if err != nil {
		t.Errorf("Failed to remove development server: %v", err)
	}

	remainingServers, err := manager.ListServers()
	if err != nil {
		t.Errorf("Failed to list remaining servers: %v", err)
	}
	if len(remainingServers) != 2 {
		t.Errorf("Expected 2 servers after removal, got %d", len(remainingServers))
	}

	// Step 10: Verify configuration file permissions
	fileInfo, err := os.Stat(configPath)
	if err != nil {
		t.Errorf("Failed to get config file info: %v", err)
	}
	expectedPerm := os.FileMode(0600)
	if fileInfo.Mode().Perm() != expectedPerm {
		t.Errorf("Expected config file permissions %v, got %v", expectedPerm, fileInfo.Mode().Perm())
	}
}

// TestConfigValidation tests various validation scenarios
func TestConfigValidation(t *testing.T) {
	tests := []struct {
		name        string
		config      Config
		expectError bool
	}{
		{
			name: "empty config is valid",
			config: Config{
				Servers: []Server{},
			},
			expectError: false,
		},
		{
			name: "valid config with one server",
			config: Config{
				Servers: []Server{
					{
						Name:    "test",
						Host:    "example.com",
						Port:    22,
						User:    "user",
						KeyPath: "~/.ssh/id_rsa",
					},
				},
			},
			expectError: false,
		},
		{
			name: "invalid config with duplicate names",
			config: Config{
				Servers: []Server{
					{
						Name:    "duplicate",
						Host:    "example1.com",
						Port:    22,
						User:    "user1",
						KeyPath: "~/.ssh/id_rsa",
					},
					{
						Name:    "duplicate",
						Host:    "example2.com",
						Port:    22,
						User:    "user2",
						KeyPath: "~/.ssh/id_rsa",
					},
				},
			},
			expectError: true,
		},
		{
			name: "invalid config with invalid server",
			config: Config{
				Servers: []Server{
					{
						Name: "", // Invalid: empty name
						Host: "example.com",
						Port: 22,
						User: "user",
					},
				},
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.expectError {
				t.Errorf("Config.Validate() error = %v, expectError %v", err, tt.expectError)
			}
		})
	}
}