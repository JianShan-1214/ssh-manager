package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"ssh-manager/internal/utils"
)

// ConfigManager defines the interface for configuration management
type ConfigManager interface {
	Load() (*Config, error)
	Save(config *Config) error
	AddServer(server Server) error
	RemoveServer(name string) error
	UpdateServer(name string, server Server) error
	GetConfigPath() string
}

// FileConfigManager implements ConfigManager using JSON files
type FileConfigManager struct {
	configPath string
	config     *Config
}

// NewFileConfigManager creates a new file-based configuration manager
func NewFileConfigManager(configPath string) *FileConfigManager {
	return &FileConfigManager{
		configPath: configPath,
	}
}

// NewDefaultConfigManager creates a configuration manager with default path
func NewDefaultConfigManager() (*FileConfigManager, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get user home directory: %w", err)
	}

	configDir := filepath.Join(homeDir, ".ssh-manager")
	configPath := filepath.Join(configDir, "config.json")

	return NewFileConfigManager(configPath), nil
}

// GetConfigPath returns the configuration file path
func (m *FileConfigManager) GetConfigPath() string {
	return m.configPath
}

// ConfigVersion represents the configuration file version
type ConfigVersion struct {
	Version string `json:"version,omitempty"`
}

// Load loads the configuration from file with backward compatibility
func (m *FileConfigManager) Load() (*Config, error) {
	// Create config directory if it doesn't exist
	configDir := filepath.Dir(m.configPath)
	if err := os.MkdirAll(configDir, 0700); err != nil {
		return nil, fmt.Errorf("failed to create config directory: %w", err)
	}

	// Check if config file exists
	if _, err := os.Stat(m.configPath); os.IsNotExist(err) {
		// Create default empty configuration
		defaultConfig := &Config{
			Servers: []Server{},
		}
		
		if err := m.Save(defaultConfig); err != nil {
			return nil, fmt.Errorf("failed to create default config: %w", err)
		}
		
		m.config = defaultConfig
		return defaultConfig, nil
	}

	// Read existing configuration file
	data, err := os.ReadFile(m.configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Try to detect config version first
	var versionCheck ConfigVersion
	json.Unmarshal(data, &versionCheck)
	
	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		// Try legacy format parsing
		if legacyConfig, legacyErr := m.parseLegacyConfig(data); legacyErr == nil {
			config = *legacyConfig
		} else {
			return nil, fmt.Errorf("failed to parse config file: %w", err)
		}
	} else {
		// Even if JSON unmarshaling succeeded, check if it's a legacy format
		// by validating the config. If validation fails, try legacy parsing.
		if err := config.Validate(); err != nil {
			if legacyConfig, legacyErr := m.parseLegacyConfig(data); legacyErr == nil {
				config = *legacyConfig
			} else {
				return nil, fmt.Errorf("failed to parse config file: %w", err)
			}
		}
	}
	
	// Set current version if not present
	if config.Version == "" {
		config.Version = "1.0"
	}

	// Migrate plaintext passwords to encrypted storage
	migrated := false
	for i := range config.Servers {
		if config.Servers[i].Password != "" && config.Servers[i].EncryptedPassword == "" {
			if err := config.Servers[i].MigratePassword(); err != nil {
				// Log warning but don't fail - user can re-enter password
				fmt.Printf("Warning: failed to migrate password for server '%s': %v\n", config.Servers[i].Name, err)
				config.Servers[i].ClearPassword()
			}
			migrated = true
		}
	}

	// Save migrated configuration
	if migrated {
		if err := m.Save(&config); err != nil {
			return nil, fmt.Errorf("failed to save migrated configuration: %w", err)
		}
	}

	// Validate the loaded configuration
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	m.config = &config
	return &config, nil
}

// Save saves the configuration to file
func (m *FileConfigManager) Save(config *Config) error {
	if config == nil {
		return fmt.Errorf("config cannot be nil")
	}
	
	// Ensure version is set
	if config.Version == "" {
		config.Version = "1.0"
	}

	// Validate configuration before saving
	if err := config.Validate(); err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}

	// Create config directory if it doesn't exist
	configDir := filepath.Dir(m.configPath)
	if err := os.MkdirAll(configDir, 0700); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// Marshal configuration to JSON
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	// Write to temporary file first, then rename for atomic operation
	tempPath := m.configPath + ".tmp"
	if err := os.WriteFile(tempPath, data, 0600); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	if err := os.Rename(tempPath, m.configPath); err != nil {
		// Clean up temp file on failure
		os.Remove(tempPath)
		return fmt.Errorf("failed to save config file: %w", err)
	}

	// Set proper file permissions
	if err := os.Chmod(m.configPath, 0600); err != nil {
		return fmt.Errorf("failed to set config file permissions: %w", err)
	}

	m.config = config
	return nil
}

// AddServer adds a new server to the configuration
func (m *FileConfigManager) AddServer(server Server) error {
	config, err := m.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	if err := config.AddServer(server); err != nil {
		return err
	}

	return m.Save(config)
}

// RemoveServer removes a server from the configuration
func (m *FileConfigManager) RemoveServer(name string) error {
	config, err := m.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	if err := config.RemoveServer(name); err != nil {
		return err
	}

	return m.Save(config)
}

// UpdateServer updates an existing server in the configuration
func (m *FileConfigManager) UpdateServer(name string, server Server) error {
	config, err := m.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	if err := config.UpdateServer(name, server); err != nil {
		return err
	}

	return m.Save(config)
}

// GetServer retrieves a server by name
func (m *FileConfigManager) GetServer(name string) (*Server, error) {
	config, err := m.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	return config.FindServer(name)
}

// ListServers returns all configured servers
func (m *FileConfigManager) ListServers() ([]Server, error) {
	config, err := m.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	return config.Servers, nil
}

// ConflictResolution defines how to handle conflicts during import
type ConflictResolution int

const (
	ConflictSkip ConflictResolution = iota
	ConflictOverwrite
	ConflictRename
)

// ImportResult contains the results of an import operation
type ImportResult struct {
	TotalServers    int
	AddedServers    int
	SkippedServers  int
	UpdatedServers  int
	RenamedServers  int
	ConflictServers []string
}

// ImportConfig imports configuration from a file with conflict resolution
func (m *FileConfigManager) ImportConfig(importPath string, resolution ConflictResolution) (*ImportResult, error) {
	data, err := os.ReadFile(importPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read import file: %w", err)
	}

	var importedConfig Config
	if err := json.Unmarshal(data, &importedConfig); err != nil {
		return nil, fmt.Errorf("failed to parse import file: %w", err)
	}

	// Validate imported configuration
	if err := importedConfig.Validate(); err != nil {
		return nil, fmt.Errorf("invalid imported configuration: %w", err)
	}

	// Load current configuration
	currentConfig, err := m.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load current config: %w", err)
	}

	result := &ImportResult{
		TotalServers:    len(importedConfig.Servers),
		ConflictServers: []string{},
	}

	// Process each imported server
	for _, importedServer := range importedConfig.Servers {
		// Check if server already exists
		existingIndex := -1
		for i, existingServer := range currentConfig.Servers {
			if existingServer.Name == importedServer.Name {
				existingIndex = i
				break
			}
		}

		if existingIndex == -1 {
			// Server doesn't exist, add it
			currentConfig.Servers = append(currentConfig.Servers, importedServer)
			result.AddedServers++
		} else {
			// Server exists, handle conflict
			result.ConflictServers = append(result.ConflictServers, importedServer.Name)
			
			switch resolution {
			case ConflictSkip:
				result.SkippedServers++
			case ConflictOverwrite:
				currentConfig.Servers[existingIndex] = importedServer
				result.UpdatedServers++
			case ConflictRename:
				// Find a unique name
				newName := m.findUniqueName(currentConfig, importedServer.Name)
				importedServer.Name = newName
				currentConfig.Servers = append(currentConfig.Servers, importedServer)
				result.RenamedServers++
			}
		}
	}

	if err := m.Save(currentConfig); err != nil {
		return nil, fmt.Errorf("failed to save imported configuration: %w", err)
	}

	return result, nil
}

// findUniqueName finds a unique name for a server by appending a number
func (m *FileConfigManager) findUniqueName(config *Config, baseName string) string {
	counter := 1
	for {
		newName := fmt.Sprintf("%s_%d", baseName, counter)
		exists := false
		for _, server := range config.Servers {
			if server.Name == newName {
				exists = true
				break
			}
		}
		if !exists {
			return newName
		}
		counter++
	}
}

// ExportResult contains the results of an export operation
type ExportResult struct {
	ExportedServers int
	FilePath        string
	FileSize        int64
}

// ExportConfig exports configuration to a file
func (m *FileConfigManager) ExportConfig(exportPath string) (*ExportResult, error) {
	config, err := m.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal config: %w", err)
	}

	// Create export directory if it doesn't exist
	exportDir := filepath.Dir(exportPath)
	if err := os.MkdirAll(exportDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create export directory: %w", err)
	}

	if err := os.WriteFile(exportPath, data, 0600); err != nil {
		return nil, fmt.Errorf("failed to write export file: %w", err)
	}

	// Get file info for result
	fileInfo, err := os.Stat(exportPath)
	if err != nil {
		return nil, fmt.Errorf("failed to get export file info: %w", err)
	}

	result := &ExportResult{
		ExportedServers: len(config.Servers),
		FilePath:        exportPath,
		FileSize:        fileInfo.Size(),
	}

	return result, nil
}

// SetServerPassword sets the password for a server with encryption
func (m *FileConfigManager) SetServerPassword(serverName, password string, savePassword bool) error {
	config, err := m.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Find the server
	for i := range config.Servers {
		if config.Servers[i].Name == serverName {
			if err := config.Servers[i].SetPassword(password, savePassword); err != nil {
				return fmt.Errorf("failed to set password for server '%s': %w", serverName, err)
			}
			return m.Save(config)
		}
	}

	return fmt.Errorf("server '%s' not found", serverName)
}

// GetServerPassword retrieves the decrypted password for a server
func (m *FileConfigManager) GetServerPassword(serverName string) (string, error) {
	config, err := m.Load()
	if err != nil {
		return "", fmt.Errorf("failed to load config: %w", err)
	}

	// Find the server
	for _, server := range config.Servers {
		if server.Name == serverName {
			return server.GetPassword()
		}
	}

	return "", fmt.Errorf("server '%s' not found", serverName)
}

// ClearServerPassword removes the password for a server
func (m *FileConfigManager) ClearServerPassword(serverName string) error {
	config, err := m.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Find the server
	for i := range config.Servers {
		if config.Servers[i].Name == serverName {
			config.Servers[i].ClearPassword()
			return m.Save(config)
		}
	}

	return fmt.Errorf("server '%s' not found", serverName)
}

// HasMasterKey checks if a master key exists for password encryption
func (m *FileConfigManager) HasMasterKey() (bool, error) {
	pm, err := utils.NewPasswordManager()
	if err != nil {
		return false, fmt.Errorf("failed to create password manager: %w", err)
	}
	return pm.HasMasterKey(), nil
}

// ResetMasterKey removes the master key (use with caution - will make encrypted passwords unrecoverable)
func (m *FileConfigManager) ResetMasterKey() error {
	pm, err := utils.NewPasswordManager()
	if err != nil {
		return fmt.Errorf("failed to create password manager: %w", err)
	}
	return pm.ResetMasterKey()
}

// parseLegacyConfig attempts to parse legacy configuration formats
func (m *FileConfigManager) parseLegacyConfig(data []byte) (*Config, error) {
	// Legacy format 1: Simple server list without version
	type LegacyConfig struct {
		Servers []struct {
			Name     string `json:"name"`
			Host     string `json:"host"`
			Port     int    `json:"port"`
			User     string `json:"user,omitempty"`
			KeyPath  string `json:"key_path,omitempty"`
			Password string `json:"password,omitempty"`
			// Legacy fields that might exist
			Username   string `json:"username,omitempty"`   // Old field name
			PrivateKey string `json:"private_key,omitempty"` // Old field name
		} `json:"servers"`
	}
	
	var legacy LegacyConfig
	if err := json.Unmarshal(data, &legacy); err != nil {
		return nil, err
	}
	
	// Convert legacy format to current format
	config := &Config{
		Version: "1.0",
		Servers: make([]Server, len(legacy.Servers)),
	}
	
	for i, legacyServer := range legacy.Servers {
		server := Server{
			Name:    legacyServer.Name,
			Host:    legacyServer.Host,
			Port:    legacyServer.Port,
			KeyPath: legacyServer.KeyPath,
		}
		
		// Handle legacy field mappings - prioritize new field names, fall back to legacy
		if legacyServer.User != "" {
			server.User = legacyServer.User
		} else if legacyServer.Username != "" {
			server.User = legacyServer.Username
		}
		
		if server.KeyPath == "" && legacyServer.PrivateKey != "" {
			server.KeyPath = legacyServer.PrivateKey
		}
		

		
		// Handle legacy password (migrate to encrypted storage)
		if legacyServer.Password != "" {
			server.Password = legacyServer.Password
			// The migration will happen in the main Load() method
		}
		
		config.Servers[i] = server
	}
	
	return config, nil
}