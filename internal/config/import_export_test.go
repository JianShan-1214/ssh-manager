package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestExportFunctionality(t *testing.T) {
	// Create temporary directory for test
	tempDir, err := os.MkdirTemp("", "ssh-manager-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create config manager with temp path
	configPath := filepath.Join(tempDir, "config.json")
	manager := NewFileConfigManager(configPath)

	// Create initial configuration
	initialConfig := &Config{
		Servers: []Server{
			{
				Name:    "existing-server",
				Host:    "192.168.1.100",
				Port:    22,
				User:    "admin",
				KeyPath: "~/.ssh/id_rsa",
			},
		},
	}

	// Save initial config
	if err := manager.Save(initialConfig); err != nil {
		t.Fatalf("Failed to save initial config: %v", err)
	}

	// Test export functionality
	exportPath := filepath.Join(tempDir, "export.json")
	result, err := manager.ExportConfig(exportPath)
	if err != nil {
		t.Fatalf("Failed to export config: %v", err)
	}

	// Verify export result
	if result.ExportedServers != 1 {
		t.Errorf("Expected 1 exported server, got %d", result.ExportedServers)
	}
	if result.FilePath != exportPath {
		t.Errorf("Expected file path %s, got %s", exportPath, result.FilePath)
	}
	if result.FileSize <= 0 {
		t.Errorf("Expected positive file size, got %d", result.FileSize)
	}

	// Verify exported file exists and has correct content
	exportedData, err := os.ReadFile(exportPath)
	if err != nil {
		t.Fatalf("Failed to read exported file: %v", err)
	}

	var exportedConfig Config
	if err := json.Unmarshal(exportedData, &exportedConfig); err != nil {
		t.Fatalf("Failed to parse exported config: %v", err)
	}

	if len(exportedConfig.Servers) != 1 {
		t.Errorf("Expected 1 server in exported config, got %d", len(exportedConfig.Servers))
	}
	if exportedConfig.Servers[0].Name != "existing-server" {
		t.Errorf("Expected server name 'existing-server', got '%s'", exportedConfig.Servers[0].Name)
	}
}

func TestImportWithConflicts(t *testing.T) {
	// Create temporary directory for test
	tempDir, err := os.MkdirTemp("", "ssh-manager-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create config manager with temp path
	configPath := filepath.Join(tempDir, "config.json")
	manager := NewFileConfigManager(configPath)

	// Create initial configuration with existing server
	initialConfig := &Config{
		Servers: []Server{
			{
				Name:    "server1",
				Host:    "192.168.1.100",
				Port:    22,
				User:    "admin",
				KeyPath: "~/.ssh/id_rsa",
			},
		},
	}

	// Save initial config
	if err := manager.Save(initialConfig); err != nil {
		t.Fatalf("Failed to save initial config: %v", err)
	}

	// Create import file with conflicting and new servers
	importConfig := &Config{
		Servers: []Server{
			{
				Name:    "server1", // Conflicts with existing
				Host:    "192.168.1.200",
				Port:    2222,
				User:    "user",
				KeyPath: "~/.ssh/id_ed25519",
			},
			{
				Name:    "server2", // New server
				Host:    "192.168.1.300",
				Port:    22,
				User:    "root",
				KeyPath: "~/.ssh/id_rsa",
			},
		},
	}

	importPath := filepath.Join(tempDir, "import.json")
	importData, err := json.MarshalIndent(importConfig, "", "  ")
	if err != nil {
		t.Fatalf("Failed to marshal import config: %v", err)
	}

	if err := os.WriteFile(importPath, importData, 0600); err != nil {
		t.Fatalf("Failed to write import file: %v", err)
	}

	// Test import with skip resolution
	result, err := manager.ImportConfig(importPath, ConflictSkip)
	if err != nil {
		t.Fatalf("Failed to import config with skip: %v", err)
	}

	if result.TotalServers != 2 {
		t.Errorf("Expected 2 total servers, got %d", result.TotalServers)
	}
	if result.AddedServers != 1 {
		t.Errorf("Expected 1 added server, got %d", result.AddedServers)
	}
	if result.SkippedServers != 1 {
		t.Errorf("Expected 1 skipped server, got %d", result.SkippedServers)
	}
	if len(result.ConflictServers) != 1 || result.ConflictServers[0] != "server1" {
		t.Errorf("Expected conflict server 'server1', got %v", result.ConflictServers)
	}

	// Verify final configuration has 2 servers (1 original + 1 new)
	finalConfig, err := manager.Load()
	if err != nil {
		t.Fatalf("Failed to load final config: %v", err)
	}

	if len(finalConfig.Servers) != 2 {
		t.Errorf("Expected 2 servers in final config, got %d", len(finalConfig.Servers))
	}

	// Verify original server1 is unchanged
	server1, err := finalConfig.FindServer("server1")
	if err != nil {
		t.Fatalf("Failed to find server1: %v", err)
	}
	if server1.Host != "192.168.1.100" {
		t.Errorf("Expected server1 host to remain '192.168.1.100', got '%s'", server1.Host)
	}

	// Verify server2 was added
	server2, err := finalConfig.FindServer("server2")
	if err != nil {
		t.Fatalf("Failed to find server2: %v", err)
	}
	if server2.Host != "192.168.1.300" {
		t.Errorf("Expected server2 host '192.168.1.300', got '%s'", server2.Host)
	}
}

func TestImportWithOverwrite(t *testing.T) {
	// Create temporary directory for test
	tempDir, err := os.MkdirTemp("", "ssh-manager-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create config manager with temp path
	configPath := filepath.Join(tempDir, "config.json")
	manager := NewFileConfigManager(configPath)

	// Create initial configuration
	initialConfig := &Config{
		Servers: []Server{
			{
				Name:    "server1",
				Host:    "192.168.1.100",
				Port:    22,
				User:    "admin",
				KeyPath: "~/.ssh/id_rsa",
			},
		},
	}

	// Save initial config
	if err := manager.Save(initialConfig); err != nil {
		t.Fatalf("Failed to save initial config: %v", err)
	}

	// Create import file with conflicting server
	importConfig := &Config{
		Servers: []Server{
			{
				Name:    "server1", // Conflicts with existing
				Host:    "192.168.1.200",
				Port:    2222,
				User:    "user",
				KeyPath: "~/.ssh/id_ed25519",
			},
		},
	}

	importPath := filepath.Join(tempDir, "import.json")
	importData, err := json.MarshalIndent(importConfig, "", "  ")
	if err != nil {
		t.Fatalf("Failed to marshal import config: %v", err)
	}

	if err := os.WriteFile(importPath, importData, 0600); err != nil {
		t.Fatalf("Failed to write import file: %v", err)
	}

	// Test import with overwrite resolution
	result, err := manager.ImportConfig(importPath, ConflictOverwrite)
	if err != nil {
		t.Fatalf("Failed to import config with overwrite: %v", err)
	}

	if result.UpdatedServers != 1 {
		t.Errorf("Expected 1 updated server, got %d", result.UpdatedServers)
	}

	// Verify server1 was overwritten
	finalConfig, err := manager.Load()
	if err != nil {
		t.Fatalf("Failed to load final config: %v", err)
	}

	server1, err := finalConfig.FindServer("server1")
	if err != nil {
		t.Fatalf("Failed to find server1: %v", err)
	}
	if server1.Host != "192.168.1.200" {
		t.Errorf("Expected server1 host to be updated to '192.168.1.200', got '%s'", server1.Host)
	}
	if server1.Port != 2222 {
		t.Errorf("Expected server1 port to be updated to 2222, got %d", server1.Port)
	}
}

func TestImportWithRename(t *testing.T) {
	// Create temporary directory for test
	tempDir, err := os.MkdirTemp("", "ssh-manager-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create config manager with temp path
	configPath := filepath.Join(tempDir, "config.json")
	manager := NewFileConfigManager(configPath)

	// Create initial configuration
	initialConfig := &Config{
		Servers: []Server{
			{
				Name:    "server1",
				Host:    "192.168.1.100",
				Port:    22,
				User:    "admin",
				KeyPath: "~/.ssh/id_rsa",
			},
		},
	}

	// Save initial config
	if err := manager.Save(initialConfig); err != nil {
		t.Fatalf("Failed to save initial config: %v", err)
	}

	// Create import file with conflicting server
	importConfig := &Config{
		Servers: []Server{
			{
				Name:    "server1", // Conflicts with existing
				Host:    "192.168.1.200",
				Port:    2222,
				User:    "user",
				KeyPath: "~/.ssh/id_ed25519",
			},
		},
	}

	importPath := filepath.Join(tempDir, "import.json")
	importData, err := json.MarshalIndent(importConfig, "", "  ")
	if err != nil {
		t.Fatalf("Failed to marshal import config: %v", err)
	}

	if err := os.WriteFile(importPath, importData, 0600); err != nil {
		t.Fatalf("Failed to write import file: %v", err)
	}

	// Test import with rename resolution
	result, err := manager.ImportConfig(importPath, ConflictRename)
	if err != nil {
		t.Fatalf("Failed to import config with rename: %v", err)
	}

	if result.RenamedServers != 1 {
		t.Errorf("Expected 1 renamed server, got %d", result.RenamedServers)
	}

	// Verify both servers exist
	finalConfig, err := manager.Load()
	if err != nil {
		t.Fatalf("Failed to load final config: %v", err)
	}

	if len(finalConfig.Servers) != 2 {
		t.Errorf("Expected 2 servers in final config, got %d", len(finalConfig.Servers))
	}

	// Verify original server1 is unchanged
	server1, err := finalConfig.FindServer("server1")
	if err != nil {
		t.Fatalf("Failed to find server1: %v", err)
	}
	if server1.Host != "192.168.1.100" {
		t.Errorf("Expected server1 host to remain '192.168.1.100', got '%s'", server1.Host)
	}

	// Verify renamed server exists
	server1_1, err := finalConfig.FindServer("server1_1")
	if err != nil {
		t.Fatalf("Failed to find renamed server1_1: %v", err)
	}
	if server1_1.Host != "192.168.1.200" {
		t.Errorf("Expected server1_1 host '192.168.1.200', got '%s'", server1_1.Host)
	}
}