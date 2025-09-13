package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFileConfigManager(t *testing.T) {
	// Create temporary directory for testing
	tempDir, err := os.MkdirTemp("", "ssh-manager-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	configPath := filepath.Join(tempDir, "config.json")
	manager := NewFileConfigManager(configPath)

	// Test loading non-existent config (should create default)
	config, err := manager.Load()
	if err != nil {
		t.Errorf("Load() error = %v", err)
	}
	if len(config.Servers) != 0 {
		t.Errorf("Expected empty config, got %d servers", len(config.Servers))
	}

	// Test adding a server
	server := Server{
		Name:    "test-server",
		Host:    "192.168.1.100",
		Port:    22,
		User:    "admin",
		KeyPath: "~/.ssh/id_rsa",
	}

	err = manager.AddServer(server)
	if err != nil {
		t.Errorf("AddServer() error = %v", err)
	}

	// Test loading config with server
	config, err = manager.Load()
	if err != nil {
		t.Errorf("Load() error = %v", err)
	}
	if len(config.Servers) != 1 {
		t.Errorf("Expected 1 server, got %d", len(config.Servers))
	}
	if config.Servers[0].Name != "test-server" {
		t.Errorf("Expected server name 'test-server', got '%s'", config.Servers[0].Name)
	}

	// Test getting a server
	foundServer, err := manager.GetServer("test-server")
	if err != nil {
		t.Errorf("GetServer() error = %v", err)
	}
	if foundServer.Name != "test-server" {
		t.Errorf("Expected server name 'test-server', got '%s'", foundServer.Name)
	}

	// Test updating a server
	updatedServer := server
	updatedServer.Port = 2222
	err = manager.UpdateServer("test-server", updatedServer)
	if err != nil {
		t.Errorf("UpdateServer() error = %v", err)
	}

	foundServer, err = manager.GetServer("test-server")
	if err != nil {
		t.Errorf("GetServer() error = %v", err)
	}
	if foundServer.Port != 2222 {
		t.Errorf("Expected port 2222, got %d", foundServer.Port)
	}

	// Test listing servers
	servers, err := manager.ListServers()
	if err != nil {
		t.Errorf("ListServers() error = %v", err)
	}
	if len(servers) != 1 {
		t.Errorf("Expected 1 server, got %d", len(servers))
	}

	// Test removing a server
	err = manager.RemoveServer("test-server")
	if err != nil {
		t.Errorf("RemoveServer() error = %v", err)
	}

	servers, err = manager.ListServers()
	if err != nil {
		t.Errorf("ListServers() error = %v", err)
	}
	if len(servers) != 0 {
		t.Errorf("Expected 0 servers after removal, got %d", len(servers))
	}
}

func TestBasicImportExport(t *testing.T) {
	// Create temporary directory for testing
	tempDir, err := os.MkdirTemp("", "ssh-manager-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	configPath := filepath.Join(tempDir, "config.json")
	exportPath := filepath.Join(tempDir, "export.json")
	manager := NewFileConfigManager(configPath)

	// Add a test server
	server := Server{
		Name:    "export-test",
		Host:    "192.168.1.200",
		Port:    22,
		User:    "testuser",
		KeyPath: "~/.ssh/test_key",
	}

	err = manager.AddServer(server)
	if err != nil {
		t.Errorf("AddServer() error = %v", err)
	}

	// Test export
	result, err := manager.ExportConfig(exportPath)
	if err != nil {
		t.Errorf("ExportConfig() error = %v", err)
	}

	// Verify export result
	if result.ExportedServers != 1 {
		t.Errorf("Expected 1 exported server, got %d", result.ExportedServers)
	}

	// Verify export file exists
	if _, err := os.Stat(exportPath); os.IsNotExist(err) {
		t.Error("Export file was not created")
	}

	// Create new manager for import test
	importConfigPath := filepath.Join(tempDir, "import_config.json")
	importManager := NewFileConfigManager(importConfigPath)

	// Test import
	importResult, err := importManager.ImportConfig(exportPath, ConflictSkip)
	if err != nil {
		t.Errorf("ImportConfig() error = %v", err)
	}

	// Verify import result
	if importResult.AddedServers != 1 {
		t.Errorf("Expected 1 added server, got %d", importResult.AddedServers)
	}

	// Verify imported server
	importedServer, err := importManager.GetServer("export-test")
	if err != nil {
		t.Errorf("GetServer() after import error = %v", err)
	}
	if importedServer.Host != "192.168.1.200" {
		t.Errorf("Expected host '192.168.1.200', got '%s'", importedServer.Host)
	}
}