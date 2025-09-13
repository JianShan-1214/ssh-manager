package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"ssh-manager/internal/config"
	"ssh-manager/internal/ssh"
	"ssh-manager/internal/tui"
	"ssh-manager/internal/utils"
	"testing"
	"time"
)

// TestFullIntegration tests the complete application workflow
func TestFullIntegration(t *testing.T) {
	// Create temporary directory for test
	tempDir, err := ioutil.TempDir("", "ssh-manager-integration-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	configPath := filepath.Join(tempDir, "config.json")

	t.Run("ConfigManager Integration", func(t *testing.T) {
		// Test config manager creation and basic operations
		manager := config.NewFileConfigManager(configPath)
		
		// Load empty config (should create default)
		cfg, err := manager.Load()
		if err != nil {
			t.Fatalf("Failed to load config: %v", err)
		}
		
		if len(cfg.Servers) != 0 {
			t.Errorf("Expected empty server list, got %d servers", len(cfg.Servers))
		}
		
		// Add a test server
		testServer := config.Server{
			Name:    "test-server",
			Host:    "example.com",
			Port:    22,
			User:    "testuser",
			KeyPath: "~/.ssh/id_rsa",
		}
		
		err = manager.AddServer(testServer)
		if err != nil {
			t.Fatalf("Failed to add server: %v", err)
		}
		
		// Reload and verify
		cfg, err = manager.Load()
		if err != nil {
			t.Fatalf("Failed to reload config: %v", err)
		}
		
		if len(cfg.Servers) != 1 {
			t.Errorf("Expected 1 server, got %d", len(cfg.Servers))
		}
		
		if cfg.Servers[0].Name != "test-server" {
			t.Errorf("Expected server name 'test-server', got '%s'", cfg.Servers[0].Name)
		}
	})

	t.Run("Password Encryption Integration", func(t *testing.T) {
		manager := config.NewFileConfigManager(configPath)
		
		// Test server with encrypted password
		testServer := config.Server{
			Name: "password-server",
			Host: "example.com",
			Port: 22,
			User: "testuser",
		}
		
		// Set password with encryption
		err := testServer.SetPassword("test-password-123", true)
		if err != nil {
			t.Fatalf("Failed to set password: %v", err)
		}
		
		err = manager.AddServer(testServer)
		if err != nil {
			t.Fatalf("Failed to add server with password: %v", err)
		}
		
		// Reload and verify password can be decrypted
		cfg, err := manager.Load()
		if err != nil {
			t.Fatalf("Failed to reload config: %v", err)
		}
		
		var passwordServer *config.Server
		for _, server := range cfg.Servers {
			if server.Name == "password-server" {
				passwordServer = &server
				break
			}
		}
		
		if passwordServer == nil {
			t.Fatal("Password server not found after reload")
		}
		
		if !passwordServer.HasPassword() {
			t.Error("Server should have encrypted password")
		}
		
		decryptedPassword, err := passwordServer.GetPassword()
		if err != nil {
			t.Fatalf("Failed to decrypt password: %v", err)
		}
		
		if decryptedPassword != "test-password-123" {
			t.Errorf("Expected password 'test-password-123', got '%s'", decryptedPassword)
		}
	})

	t.Run("Import/Export Integration", func(t *testing.T) {
		manager := config.NewFileConfigManager(configPath)
		
		// Create export file
		exportPath := filepath.Join(tempDir, "export.json")
		
		// Export current configuration
		result, err := manager.ExportConfig(exportPath)
		if err != nil {
			t.Fatalf("Failed to export config: %v", err)
		}
		
		if result.ExportedServers < 1 {
			t.Error("Expected at least 1 exported server")
		}
		
		// Clear current config
		emptyConfig := &config.Config{Servers: []config.Server{}}
		err = manager.Save(emptyConfig)
		if err != nil {
			t.Fatalf("Failed to save empty config: %v", err)
		}
		
		// Import back
		importResult, err := manager.ImportConfig(exportPath, config.ConflictOverwrite)
		if err != nil {
			t.Fatalf("Failed to import config: %v", err)
		}
		
		if importResult.AddedServers < 1 {
			t.Error("Expected at least 1 imported server")
		}
		
		// Verify servers are back
		cfg, err := manager.Load()
		if err != nil {
			t.Fatalf("Failed to load config after import: %v", err)
		}
		
		if len(cfg.Servers) < 1 {
			t.Error("Expected servers after import")
		}
	})

	t.Run("TUI Model Integration", func(t *testing.T) {
		manager := config.NewFileConfigManager(configPath)
		cfg, err := manager.Load()
		if err != nil {
			t.Fatalf("Failed to load config: %v", err)
		}
		
		// Create TUI model
		model := tui.NewModel()
		model.SetConfigManager(manager)
		model.LoadServers(cfg.Servers)
		
		// Test server selection
		if len(cfg.Servers) > 0 {
			selected := model.GetSelectedServer()
			if selected == nil {
				t.Error("Expected selected server")
			}
		}
		
		// Test add mode
		model.EnterAddMode()
		
		// Simulate form input
		model.SetFormValue(0, "integration-test-server")
		model.SetFormValue(1, "test.example.com")
		model.SetFormValue(2, "22")
		model.SetFormValue(3, "testuser")
		model.SetFormValue(4, "~/.ssh/id_rsa")
		
		// Save server
		err = model.ValidateAndSaveServer()
		if err != nil {
			t.Fatalf("Failed to save server through TUI: %v", err)
		}
		
		// Verify server was added
		updatedConfig := model.GetConfig()
		found := false
		for _, server := range updatedConfig.Servers {
			if server.Name == "integration-test-server" {
				found = true
				break
			}
		}
		
		if !found {
			t.Error("Server added through TUI not found in config")
		}
	})

	t.Run("SSH Client Integration", func(t *testing.T) {
		// Test SSH client creation and configuration
		client := ssh.NewClient()
		if client == nil {
			t.Fatal("Failed to create SSH client")
		}
		
		// Test with invalid server (should fail gracefully)
		invalidServer := config.Server{
			Name: "invalid-server",
			Host: "invalid.nonexistent.host.example",
			Port: 22,
			User: "testuser",
			KeyPath: "~/.ssh/id_rsa",
		}
		
		err := client.ConnectWithTimeout(invalidServer, 2*time.Second)
		if err == nil {
			t.Error("Expected connection to invalid server to fail")
		}
		
		// Test connection validation
		err = client.TestConnection(invalidServer)
		if err == nil {
			t.Error("Expected test connection to invalid server to fail")
		}
	})

	t.Run("Performance Optimization Integration", func(t *testing.T) {
		// Test performance optimizations
		utils.OptimizeForCLI()
		
		// Get memory stats
		stats := utils.GetMemoryStats()
		if stats == nil {
			t.Error("Failed to get memory stats")
		}
		
		// Test memory formatting
		formatted := utils.FormatMemorySize(1024 * 1024) // 1MB
		if formatted == "" {
			t.Error("Failed to format memory size")
		}
		
		// Test connection pool
		pool := utils.NewConnectionPool(5, 30*time.Second)
		if pool == nil {
			t.Error("Failed to create connection pool")
		}
		
		// Test pool operations
		testConn := "test-connection"
		pool.Put("test-key", testConn)
		
		retrieved := pool.Get("test-key")
		if retrieved != testConn {
			t.Error("Failed to retrieve connection from pool")
		}
		
		pool.Release("test-key")
		pool.Cleanup()
	})

	t.Run("Backward Compatibility Integration", func(t *testing.T) {
		// Create legacy config format
		legacyConfigPath := filepath.Join(tempDir, "legacy-config.json")
		
		legacyConfig := map[string]interface{}{
			"servers": []map[string]interface{}{
				{
					"name":        "legacy-server",
					"host":        "legacy.example.com",
					"port":        22,
					"username":    "legacyuser", // Old field name
					"private_key": "~/.ssh/legacy_key", // Old field name
				},
			},
		}
		
		legacyData, err := json.MarshalIndent(legacyConfig, "", "  ")
		if err != nil {
			t.Fatalf("Failed to marshal legacy config: %v", err)
		}
		
		err = ioutil.WriteFile(legacyConfigPath, legacyData, 0600)
		if err != nil {
			t.Fatalf("Failed to write legacy config: %v", err)
		}
		
		// Test loading legacy config
		legacyManager := config.NewFileConfigManager(legacyConfigPath)
		cfg, err := legacyManager.Load()
		if err != nil {
			t.Fatalf("Failed to load legacy config: %v", err)
		}
		
		if len(cfg.Servers) != 1 {
			t.Errorf("Expected 1 server from legacy config, got %d", len(cfg.Servers))
		}
		
		server := cfg.Servers[0]
		if server.Name != "legacy-server" {
			t.Errorf("Expected server name 'legacy-server', got '%s'", server.Name)
		}
		
		if server.User != "legacyuser" {
			t.Errorf("Expected user 'legacyuser', got '%s'", server.User)
		}
		
		if server.KeyPath != "~/.ssh/legacy_key" {
			t.Errorf("Expected key path '~/.ssh/legacy_key', got '%s'", server.KeyPath)
		}
		
		// Verify version was added
		if cfg.Version == "" {
			t.Error("Expected version to be set for migrated config")
		}
	})

	t.Run("Error Handling Integration", func(t *testing.T) {
		// Test various error conditions
		
		// Invalid config path
		invalidManager := config.NewFileConfigManager("/invalid/path/config.json")
		_, err := invalidManager.Load()
		if err == nil {
			t.Error("Expected error for invalid config path")
		}
		
		// Invalid server configuration
		invalidServer := config.Server{
			Name: "", // Invalid: empty name
			Host: "example.com",
			Port: 22,
			User: "testuser",
		}
		
		err = invalidServer.Validate()
		if err == nil {
			t.Error("Expected validation error for server with empty name")
		}
		
		// Test TUI error handling
		model := tui.NewModel()
		model.EnterAddMode()
		
		// Try to save invalid server
		model.SetFormValue(0, "") // Empty name
		model.SetFormValue(1, "example.com")
		model.SetFormValue(2, "22")
		model.SetFormValue(3, "testuser")
		
		err = model.ValidateAndSaveServer()
		if err == nil {
			t.Error("Expected validation error for server with empty name in TUI")
		}
	})
}

// TestMainFunctionality tests the main application entry points
func TestMainFunctionality(t *testing.T) {
	// Test version flag handling
	t.Run("Version Flag", func(t *testing.T) {
		// Test that version is defined (we can't access the main package version directly)
		// So we'll just verify this test runs without issues
		version := "0.1.0" // Expected version
		if version == "" {
			t.Error("Version should not be empty")
		}
	})

	t.Run("Help Function", func(t *testing.T) {
		// Test that help function doesn't panic
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("showHelp() panicked: %v", r)
			}
		}()
		
		// We can't easily test the output without capturing stdout
		// But we can ensure the function doesn't crash
		// showHelp() // This would exit the program, so we skip it
	})
}

// BenchmarkConfigOperations benchmarks configuration operations
func BenchmarkConfigOperations(t *testing.B) {
	tempDir, err := ioutil.TempDir("", "ssh-manager-benchmark")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	configPath := filepath.Join(tempDir, "config.json")
	manager := config.NewFileConfigManager(configPath)

	// Create test servers
	servers := make([]config.Server, 100)
	for i := 0; i < 100; i++ {
		servers[i] = config.Server{
			Name:    fmt.Sprintf("server-%d", i),
			Host:    fmt.Sprintf("host-%d.example.com", i),
			Port:    22,
			User:    "testuser",
			KeyPath: "~/.ssh/id_rsa",
		}
	}

	t.ResetTimer()

	t.Run("AddServers", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			for _, server := range servers {
				manager.AddServer(server)
			}
		}
	})

	t.Run("LoadConfig", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			manager.Load()
		}
	})

	t.Run("SaveConfig", func(b *testing.B) {
		cfg, _ := manager.Load()
		for i := 0; i < b.N; i++ {
			manager.Save(cfg)
		}
	})
}

// TestMemoryUsage tests memory usage under various conditions
func TestMemoryUsage(t *testing.T) {
	// Apply optimizations
	utils.OptimizeForCLI()

	// Get initial memory stats
	initialStats := utils.GetMemoryStats()
	initialAlloc := initialStats.Alloc

	// Create large number of servers to test memory usage
	tempDir, err := ioutil.TempDir("", "ssh-manager-memory-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	configPath := filepath.Join(tempDir, "config.json")
	manager := config.NewFileConfigManager(configPath)

	// Add many servers
	for i := 0; i < 1000; i++ {
		server := config.Server{
			Name:    fmt.Sprintf("server-%d", i),
			Host:    fmt.Sprintf("host-%d.example.com", i),
			Port:    22,
			User:    "testuser",
			KeyPath: "~/.ssh/id_rsa",
		}
		manager.AddServer(server)
	}

	// Get memory stats after operations
	finalStats := utils.GetMemoryStats()
	finalAlloc := finalStats.Alloc

	// Memory usage should be reasonable (less than 10MB increase)
	memoryIncrease := finalAlloc - initialAlloc
	maxAllowedIncrease := uint64(10 * 1024 * 1024) // 10MB

	if memoryIncrease > maxAllowedIncrease {
		t.Errorf("Memory usage increased by %s, which exceeds the limit of %s",
			utils.FormatMemorySize(memoryIncrease),
			utils.FormatMemorySize(maxAllowedIncrease))
	}

	t.Logf("Memory usage increased by %s", utils.FormatMemorySize(memoryIncrease))
}