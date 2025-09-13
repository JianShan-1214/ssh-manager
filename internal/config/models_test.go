package config

import (
	"testing"
)

func TestServerValidation(t *testing.T) {
	tests := []struct {
		name    string
		server  Server
		wantErr bool
	}{
		{
			name: "valid server with key auth",
			server: Server{
				Name:    "test-server",
				Host:    "192.168.1.100",
				Port:    22,
				User:    "admin",
				KeyPath: "~/.ssh/id_rsa",
			},
			wantErr: false,
		},
		{
			name: "valid server with password auth",
			server: Server{
				Name:     "test-server",
				Host:     "example.com",
				Port:     2222,
				User:     "user",
				Password: "password",
			},
			wantErr: false,
		},
		{
			name: "empty name",
			server: Server{
				Name:    "",
				Host:    "192.168.1.100",
				Port:    22,
				User:    "admin",
				KeyPath: "~/.ssh/id_rsa",
			},
			wantErr: true,
		},
		{
			name: "empty host",
			server: Server{
				Name:    "test-server",
				Host:    "",
				Port:    22,
				User:    "admin",
				KeyPath: "~/.ssh/id_rsa",
			},
			wantErr: true,
		},
		{
			name: "invalid port",
			server: Server{
				Name:    "test-server",
				Host:    "192.168.1.100",
				Port:    0,
				User:    "admin",
				KeyPath: "~/.ssh/id_rsa",
			},
			wantErr: true,
		},
		{
			name: "empty user",
			server: Server{
				Name:    "test-server",
				Host:    "192.168.1.100",
				Port:    22,
				User:    "",
				KeyPath: "~/.ssh/id_rsa",
			},
			wantErr: true,
		},
		{
			name: "no auth method (valid - can use SSH agent)",
			server: Server{
				Name: "test-server",
				Host: "192.168.1.100",
				Port: 22,
				User: "admin",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.server.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Server.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestConfigOperations(t *testing.T) {
	config := &Config{
		Servers: []Server{},
	}

	// Test adding a server
	server1 := Server{
		Name:    "server1",
		Host:    "192.168.1.100",
		Port:    22,
		User:    "admin",
		KeyPath: "~/.ssh/id_rsa",
	}

	err := config.AddServer(server1)
	if err != nil {
		t.Errorf("AddServer() error = %v", err)
	}

	if len(config.Servers) != 1 {
		t.Errorf("Expected 1 server, got %d", len(config.Servers))
	}

	// Test finding a server
	found, err := config.FindServer("server1")
	if err != nil {
		t.Errorf("FindServer() error = %v", err)
	}
	if found.Name != "server1" {
		t.Errorf("Expected server name 'server1', got '%s'", found.Name)
	}

	// Test duplicate server name
	err = config.AddServer(server1)
	if err == nil {
		t.Error("Expected error when adding duplicate server")
	}

	// Test removing a server
	err = config.RemoveServer("server1")
	if err != nil {
		t.Errorf("RemoveServer() error = %v", err)
	}

	if len(config.Servers) != 0 {
		t.Errorf("Expected 0 servers after removal, got %d", len(config.Servers))
	}

	// Test removing non-existent server
	err = config.RemoveServer("nonexistent")
	if err == nil {
		t.Error("Expected error when removing non-existent server")
	}
}

func TestHostnameValidation(t *testing.T) {
	tests := []struct {
		hostname string
		valid    bool
	}{
		{"example.com", true},
		{"sub.example.com", true},
		{"192.168.1.1", true}, // This will be handled by IP validation
		{"localhost", true},
		{"", false},
		{"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", false}, // Too long label (64 chars)
		{"-example.com", false}, // Starts with hyphen
		{"example-.com", false}, // Ends with hyphen
		{"ex@mple.com", false},  // Invalid character
	}

	for _, tt := range tests {
		t.Run(tt.hostname, func(t *testing.T) {
			result := isValidHostname(tt.hostname)
			if result != tt.valid {
				t.Errorf("isValidHostname(%s) = %v, want %v", tt.hostname, result, tt.valid)
			}
		})
	}
}