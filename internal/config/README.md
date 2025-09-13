# Configuration Management

This package provides configuration management for the SSH Manager CLI tool.

## Features

- **Server Configuration**: Define and manage SSH server configurations with validation
- **JSON Storage**: Simple JSON-based configuration file storage
- **CRUD Operations**: Create, read, update, and delete server configurations
- **Import/Export**: Import and export configurations for backup and sharing
- **Validation**: Comprehensive validation for server configurations and hostnames
- **Security**: Proper file permissions (600) for configuration files

## Usage

### Basic Usage

```go
package main

import (
    "fmt"
    "ssh-manager/internal/config"
)

func main() {
    // Create a configuration manager with default path (~/.ssh-manager/config.json)
    manager, err := config.NewDefaultConfigManager()
    if err != nil {
        panic(err)
    }

    // Add a new server
    server := config.Server{
        Name:    "production",
        Host:    "prod.example.com",
        Port:    22,
        User:    "admin",
        KeyPath: "~/.ssh/id_rsa",
    }

    err = manager.AddServer(server)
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

    fmt.Printf("Found %d servers:\n", len(servers))
    for _, s := range servers {
        fmt.Printf("- %s (%s@%s:%d)\n", s.Name, s.User, s.Host, s.Port)
    }
}
```

### Server Configuration

```go
// Key-based authentication
server := config.Server{
    Name:    "production",
    Host:    "192.168.1.100",
    Port:    22,
    User:    "admin",
    KeyPath: "~/.ssh/id_rsa",
}

// Password-based authentication
server := config.Server{
    Name:     "development",
    Host:     "dev.example.com",
    Port:     2222,
    User:     "developer",
    Password: "encrypted_password", // Will be encrypted when stored
}
```

### Configuration File Format

The configuration is stored as JSON in `~/.ssh-manager/config.json`:

```json
{
  "servers": [
    {
      "name": "production",
      "host": "192.168.1.100",
      "port": 22,
      "user": "admin",
      "key_path": "~/.ssh/id_rsa"
    },
    {
      "name": "development",
      "host": "dev.example.com",
      "port": 2222,
      "user": "developer",
      "password": "encrypted_password_hash"
    }
  ]
}
```

## Validation

The package includes comprehensive validation:

- **Server Names**: Must be non-empty and unique
- **Hostnames**: Validates both IP addresses and domain names
- **Ports**: Must be between 1-65535
- **Users**: Must be non-empty
- **Authentication**: At least one of key_path or password must be specified

## Security

- Configuration files are created with 600 permissions (user read/write only)
- Configuration directory is created with 700 permissions
- Atomic file operations prevent corruption during saves
- Password storage is designed for encryption (implementation in crypto utils)

## Error Handling

All operations return descriptive errors:

```go
err := manager.AddServer(invalidServer)
if err != nil {
    // Handle specific error types
    fmt.Printf("Validation failed: %v\n", err)
}
```

## Testing

The package includes comprehensive tests:

```bash
go test ./internal/config -v
```

Tests cover:
- Server validation
- Configuration CRUD operations
- File I/O operations
- Import/export functionality
- Error conditions
- Integration scenarios