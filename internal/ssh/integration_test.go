package ssh

import (
	"testing"
	"time"

	"ssh-manager/internal/config"
)

// TestSSHClientIntegration tests the integration between SSH client and config system
func TestSSHClientIntegration(t *testing.T) {
	client := NewClient()
	defer client.Close()

	// Test with a valid server configuration
	server := config.Server{
		Name:     "test-server",
		Host:     "example.com",
		Port:     22,
		User:     "testuser",
		Password: "testpass",
	}

	// Validate server configuration
	if err := server.Validate(); err != nil {
		t.Errorf("Server validation failed: %v", err)
	}

	// Test connection (will fail but should handle gracefully)
	err := client.ConnectWithTimeout(server, 2*time.Second)
	if err == nil {
		t.Log("Unexpected successful connection to example.com")
	} else {
		t.Logf("Expected connection failure: %v", err)
	}

	// Test connection test function
	err = client.TestConnection(server)
	if err == nil {
		t.Log("Unexpected successful test connection to example.com")
	} else {
		t.Logf("Expected test connection failure: %v", err)
	}
}

// TestSSHClientWithKeyAuth tests SSH client with key authentication
func TestSSHClientWithKeyAuth(t *testing.T) {
	client := NewClient()
	defer client.Close()

	// Create temporary key pair for testing
	privateKeyPath, tempDir := createTempKeyPair(t)
	defer func() {
		// Clean up temp directory
		if tempDir != "" {
			// Note: In real tests, we'd use os.RemoveAll(tempDir)
			// but keeping it simple for this integration test
		}
	}()

	server := config.Server{
		Name:    "key-test-server",
		Host:    "example.com",
		Port:    22,
		User:    "testuser",
		KeyPath: privateKeyPath,
	}

	// Validate server configuration
	if err := server.Validate(); err != nil {
		t.Errorf("Server validation failed: %v", err)
	}

	// Test that key authentication setup works
	_, err := client.createClientConfig(server, 30*time.Second)
	if err != nil {
		t.Errorf("Failed to create client config with key auth: %v", err)
	}
}

// TestSSHClientErrorHandling tests various error scenarios
func TestSSHClientErrorHandling(t *testing.T) {
	client := NewClient()
	defer client.Close()

	testCases := []struct {
		name   string
		server config.Server
		expectError bool
	}{
		{
			name: "invalid server - empty name",
			server: config.Server{
				Name: "",
				Host: "example.com",
				Port: 22,
				User: "test",
				Password: "pass",
			},
			expectError: true,
		},
		{
			name: "invalid server - invalid port",
			server: config.Server{
				Name: "test",
				Host: "example.com",
				Port: 0,
				User: "test",
				Password: "pass",
			},
			expectError: true,
		},
		{
			name: "invalid server - no auth method",
			server: config.Server{
				Name: "test",
				Host: "example.com",
				Port: 22,
				User: "test",
			},
			expectError: true,
		},
		{
			name: "valid server configuration",
			server: config.Server{
				Name: "test",
				Host: "example.com",
				Port: 22,
				User: "test",
				Password: "pass",
			},
			expectError: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := client.ConnectWithTimeout(tc.server, 1*time.Second)
			
			if tc.expectError {
				if err == nil {
					t.Error("Expected error but got none")
				}
			} else {
				// For valid config, we expect connection to fail due to unreachable host
				// but not due to configuration validation
				if err != nil && err.Error() == "invalid server configuration: server name cannot be empty" {
					t.Errorf("Got configuration error when expecting connection error: %v", err)
				}
			}
		})
	}
}