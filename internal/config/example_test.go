package config

import (
	"fmt"
	"os"
	"path/filepath"
)

// Example demonstrates basic usage of the configuration manager
func ExampleFileConfigManager() {
	// Create temporary directory for this example
	tempDir, _ := os.MkdirTemp("", "ssh-manager-example")
	defer os.RemoveAll(tempDir)

	configPath := filepath.Join(tempDir, "config.json")
	manager := NewFileConfigManager(configPath)

	// Create a new server configuration
	server := Server{
		Name:    "production-server",
		Host:    "192.168.1.100",
		Port:    22,
		User:    "admin",
		KeyPath: "~/.ssh/id_rsa",
	}

	// Add the server to configuration
	err := manager.AddServer(server)
	if err != nil {
		fmt.Printf("Error adding server: %v\n", err)
		return
	}

	// List all servers
	servers, err := manager.ListServers()
	if err != nil {
		fmt.Printf("Error listing servers: %v\n", err)
		return
	}

	fmt.Printf("Found %d server(s):\n", len(servers))
	for _, s := range servers {
		fmt.Printf("- %s (%s@%s:%d)\n", s.Name, s.User, s.Host, s.Port)
	}

	// Get a specific server
	foundServer, err := manager.GetServer("production-server")
	if err != nil {
		fmt.Printf("Error finding server: %v\n", err)
		return
	}

	fmt.Printf("Server details: %s uses key at %s\n", foundServer.Name, foundServer.KeyPath)

	// Output:
	// Found 1 server(s):
	// - production-server (admin@192.168.1.100:22)
	// Server details: production-server uses key at ~/.ssh/id_rsa
}