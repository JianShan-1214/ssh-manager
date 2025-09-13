package config

import (
	"errors"
	"fmt"
	"net"
	"strings"
	"ssh-manager/internal/utils"
)

// Server represents an SSH server configuration
type Server struct {
	Name            string `json:"name"`
	Host            string `json:"host"`
	Port            int    `json:"port"`
	User            string `json:"user"`
	KeyPath         string `json:"key_path,omitempty"`
	Password        string `json:"password,omitempty"`         // Optional, encrypted storage
	EncryptedPassword string `json:"encrypted_password,omitempty"` // Encrypted password storage
	SavePassword    bool   `json:"save_password,omitempty"`    // User preference for password storage
}

// Config represents the application configuration
type Config struct {
	Version string   `json:"version,omitempty"`
	Servers []Server `json:"servers"`
}

// Validate validates the server configuration
func (s *Server) Validate() error {
	if strings.TrimSpace(s.Name) == "" {
		return errors.New("server name cannot be empty")
	}

	if strings.TrimSpace(s.Host) == "" {
		return errors.New("server host cannot be empty")
	}

	// Validate host format (IP or hostname)
	if net.ParseIP(s.Host) == nil {
		// If not an IP, check if it's a valid hostname
		if !isValidHostname(s.Host) {
			return fmt.Errorf("invalid host format: %s", s.Host)
		}
	}

	if s.Port <= 0 || s.Port > 65535 {
		return fmt.Errorf("invalid port number: %d (must be between 1-65535)", s.Port)
	}

	if strings.TrimSpace(s.User) == "" {
		return errors.New("username cannot be empty")
	}

	// Authentication method is optional - SSH agent or interactive auth can be used
	// if neither key_path nor password is specified

	return nil
}

// Validate validates the entire configuration
func (c *Config) Validate() error {
	// Empty configuration is valid (allows for initial empty state)
	if len(c.Servers) == 0 {
		return nil
	}

	serverNames := make(map[string]bool)
	for i, server := range c.Servers {
		if err := server.Validate(); err != nil {
			return fmt.Errorf("server %d validation failed: %w", i+1, err)
		}

		// Check for duplicate server names
		if serverNames[server.Name] {
			return fmt.Errorf("duplicate server name: %s", server.Name)
		}
		serverNames[server.Name] = true
	}

	return nil
}

// FindServer finds a server by name
func (c *Config) FindServer(name string) (*Server, error) {
	for _, server := range c.Servers {
		if server.Name == name {
			return &server, nil
		}
	}
	return nil, fmt.Errorf("server '%s' not found", name)
}

// AddServer adds a new server to the configuration
func (c *Config) AddServer(server Server) error {
	if err := server.Validate(); err != nil {
		return fmt.Errorf("invalid server configuration: %w", err)
	}

	// Check for duplicate names
	for _, existing := range c.Servers {
		if existing.Name == server.Name {
			return fmt.Errorf("server with name '%s' already exists", server.Name)
		}
	}

	c.Servers = append(c.Servers, server)
	return nil
}

// RemoveServer removes a server by name
func (c *Config) RemoveServer(name string) error {
	for i, server := range c.Servers {
		if server.Name == name {
			c.Servers = append(c.Servers[:i], c.Servers[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("server '%s' not found", name)
}

// UpdateServer updates an existing server configuration
func (c *Config) UpdateServer(name string, updatedServer Server) error {
	if err := updatedServer.Validate(); err != nil {
		return fmt.Errorf("invalid server configuration: %w", err)
	}

	for i, server := range c.Servers {
		if server.Name == name {
			// If name is being changed, check for duplicates
			if updatedServer.Name != name {
				for _, existing := range c.Servers {
					if existing.Name == updatedServer.Name {
						return fmt.Errorf("server with name '%s' already exists", updatedServer.Name)
					}
				}
			}
			c.Servers[i] = updatedServer
			return nil
		}
	}
	return fmt.Errorf("server '%s' not found", name)
}

// SetPassword sets and optionally encrypts the password for the server
func (s *Server) SetPassword(password string, savePassword bool) error {
	s.SavePassword = savePassword
	
	if !savePassword {
		// Clear any stored passwords
		s.Password = ""
		s.EncryptedPassword = ""
		return nil
	}

	if password == "" {
		s.Password = ""
		s.EncryptedPassword = ""
		return nil
	}

	// Encrypt the password
	pm, err := utils.NewPasswordManager()
	if err != nil {
		return fmt.Errorf("failed to create password manager: %w", err)
	}

	encryptedPassword, err := pm.EncryptPassword(password)
	if err != nil {
		return fmt.Errorf("failed to encrypt password: %w", err)
	}

	s.EncryptedPassword = encryptedPassword
	s.Password = "" // Clear plaintext password
	return nil
}

// GetPassword retrieves the decrypted password for the server
func (s *Server) GetPassword() (string, error) {
	// If plaintext password is set (for backward compatibility or testing)
	if s.Password != "" {
		// Check if it looks like an encrypted password (base64 encoded)
		if len(s.Password) > 50 && isBase64(s.Password) {
			// Treat as encrypted password
			pm, err := utils.NewPasswordManager()
			if err != nil {
				return "", fmt.Errorf("failed to create password manager: %w", err)
			}

			password, err := pm.DecryptPassword(s.Password)
			if err != nil {
				return "", fmt.Errorf("failed to decrypt password from password field: %w", err)
			}
			return password, nil
		}
		// Return as plaintext (for backward compatibility)
		return s.Password, nil
	}

	// If no encrypted password is stored
	if s.EncryptedPassword == "" {
		return "", nil
	}

	// Decrypt the password from encrypted_password field
	pm, err := utils.NewPasswordManager()
	if err != nil {
		return "", fmt.Errorf("failed to create password manager: %w", err)
	}

	password, err := pm.DecryptPassword(s.EncryptedPassword)
	if err != nil {
		return "", fmt.Errorf("failed to decrypt password: %w", err)
	}

	return password, nil
}

// HasPassword returns true if the server has a password configured
func (s *Server) HasPassword() bool {
	return s.Password != "" || s.EncryptedPassword != ""
}

// ClearPassword removes all password data from the server
func (s *Server) ClearPassword() {
	s.Password = ""
	s.EncryptedPassword = ""
	s.SavePassword = false
}

// MigratePassword migrates plaintext password to encrypted storage
func (s *Server) MigratePassword() error {
	if s.Password == "" {
		return nil // Nothing to migrate
	}

	// Encrypt the existing plaintext password
	if err := s.SetPassword(s.Password, true); err != nil {
		return fmt.Errorf("failed to migrate password: %w", err)
	}

	return nil
}

// isValidHostname checks if a string is a valid hostname
func isValidHostname(hostname string) bool {
	if len(hostname) == 0 || len(hostname) > 253 {
		return false
	}

	// Remove trailing dot if present
	if hostname[len(hostname)-1] == '.' {
		hostname = hostname[:len(hostname)-1]
	}

	parts := strings.Split(hostname, ".")
	for _, part := range parts {
		if len(part) == 0 || len(part) > 63 {
			return false
		}
		
		// Check if part contains only valid characters
		for _, char := range part {
			if !((char >= 'a' && char <= 'z') || 
				 (char >= 'A' && char <= 'Z') || 
				 (char >= '0' && char <= '9') || 
				 char == '-') {
				return false
			}
		}
		
		// Cannot start or end with hyphen
		if part[0] == '-' || part[len(part)-1] == '-' {
			return false
		}
	}

	return true
}

// isBase64 checks if a string is valid base64 encoding
func isBase64(s string) bool {
	if len(s) == 0 {
		return false
	}
	// Check if string contains only valid base64 characters
	for _, c := range s {
		if !((c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || 
			 (c >= '0' && c <= '9') || c == '+' || c == '/' || c == '=') {
			return false
		}
	}
	return true
}