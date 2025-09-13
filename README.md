# SSH Manager CLI

A modern, secure SSH connection manager with an intuitive TUI (Terminal User Interface) built in Go.

## Features

- 🚀 **Fast & Lightweight**: Optimized for performance with minimal memory usage
- 🔐 **Secure**: AES-256-GCM encrypted password storage with master key protection
- 🎨 **Beautiful TUI**: Intuitive terminal interface built with Bubble Tea
- 🔑 **Multiple Auth Methods**: Support for SSH keys, passwords, and interactive authentication
- 📁 **Import/Export**: Easy configuration backup and sharing with conflict resolution
- 🔍 **Smart Search**: Real-time server filtering and search functionality
- 🌐 **Cross-Platform**: Works on macOS, Linux, and Windows
- 📊 **Connection Management**: Direct connection via command line or interactive TUI

## Installation

### From Source

```bash
git clone https://github.com/your-username/ssh-manager.git
cd ssh-manager
go build -o ssh-manager
sudo mv ssh-manager /usr/local/bin/
```

### Using Go Install

```bash
go install github.com/your-username/ssh-manager@latest
```

## Quick Start

1. **Add your first server**:
   ```bash
   ssh-manager add
   ```

2. **Launch the TUI to see all servers**:
   ```bash
   ssh-manager
   ```

3. **Connect directly to a server**:
   ```bash
   ssh-manager production-server
   ```

## Usage

### Command Line Interface

```bash
# Start interactive TUI
ssh-manager

# Connect directly to a server
ssh-manager <server-name>

# Add new server interactively
ssh-manager add

# Import server configurations
ssh-manager import <file>

# Export server configurations
ssh-manager export <file>

# Show help
ssh-manager --help

# Show version
ssh-manager --version
```

### TUI Keyboard Shortcuts

#### Navigation
- `↑/↓` or `k/j` - Navigate server list
- `Enter` - Connect to selected server
- `/` or `Ctrl+F` - Search servers
- `?` or `F1` - Show detailed help
- `q` or `Ctrl+C` - Quit application

#### Server Management
- `a` - Add new server
- `e` - Edit selected server
- `d` - Delete selected server

#### Form Editing
- `Tab/↑↓` - Navigate form fields
- `Space` - Toggle checkboxes
- `Enter/Ctrl+S` - Save changes
- `Ctrl+R` - Reset form
- `Esc` - Cancel

## Configuration

### Configuration File

SSH Manager stores configuration in `~/.ssh-manager/config.json`:

```json
{
  "version": "1.0",
  "servers": [
    {
      "name": "production-server",
      "host": "192.168.1.100",
      "port": 22,
      "user": "admin",
      "key_path": "~/.ssh/id_rsa"
    },
    {
      "name": "dev-server",
      "host": "dev.example.com",
      "port": 2222,
      "user": "developer",
      "encrypted_password": "encrypted_password_data",
      "save_password": true
    }
  ]
}
```

### Authentication Methods

#### SSH Key Authentication (Recommended)
```bash
# Most secure method
Key Path: ~/.ssh/id_rsa
# Supports: RSA, ECDSA, Ed25519 keys
# Supports: Password-protected keys
```

#### Password Authentication
```bash
# Encrypted storage with AES-256-GCM
# Optional: Save password securely
# Interactive: Prompt on each connection
```

#### Interactive Authentication
```bash
# Keyboard-interactive authentication
# Multi-factor authentication support
# Fallback for complex auth scenarios
```

## Import/Export

### Export Configuration

```bash
# Export all servers to a file
ssh-manager export backup.json

# Export with timestamp
ssh-manager export ~/backups/ssh-backup-$(date +%Y%m%d).json
```

### Import Configuration

```bash
# Import servers from a file
ssh-manager import servers.json

# Conflict resolution options:
# 1. Skip - Keep existing servers (default)
# 2. Overwrite - Replace existing servers
# 3. Rename - Add suffix to conflicting names
```

## Security Features

### Password Encryption
- **Algorithm**: AES-256-GCM symmetric encryption
- **Key Derivation**: PBKDF2 with random salt
- **Master Key**: System-specific encryption key
- **Storage**: Encrypted passwords in configuration file

### File Permissions
- **Config Directory**: `700` (user read/write/execute only)
- **Config File**: `600` (user read/write only)
- **Export Files**: `600` (user read/write only)

### SSH Security
- **Host Key Verification**: Configurable (currently disabled for ease of use)
- **Connection Timeout**: Configurable timeout settings
- **SSH Agent Integration**: Automatic SSH agent support

## Performance Optimizations

### Memory Management
- **Garbage Collection**: Optimized for CLI usage (50% GC target)
- **Memory Limit**: 50MB default limit for CLI tools
- **Periodic Cleanup**: Automatic memory cleanup every 15 seconds

### Connection Optimization
- **Connection Pooling**: Reuse connections when possible
- **Timeout Management**: Configurable connection timeouts
- **Error Handling**: Detailed error messages with troubleshooting tips

### UI Performance
- **Render Throttling**: 60 FPS maximum render rate
- **Search Optimization**: Real-time filtering with minimal CPU usage
- **Memory Efficient**: Minimal memory footprint for large server lists

## Troubleshooting

### Common Issues

#### Connection Refused
```bash
# Check if SSH service is running
telnet <host> <port>

# Check firewall settings
# Verify SSH daemon configuration
```

#### Authentication Failed
```bash
# Verify credentials
# Check SSH key permissions (600 for private key)
# Ensure user exists on target system
```

#### Permission Denied
```bash
# Check SSH configuration on server
# Verify user has SSH access
# Check /etc/ssh/sshd_config settings
```

#### Host Unreachable
```bash
# Test basic connectivity
ping <host>

# Check DNS resolution
nslookup <host>

# Verify network configuration
```

### Debug Mode

Enable verbose SSH logging:
```bash
# Use external SSH with verbose output
ssh -v user@host

# Check SSH Manager logs
# Configuration validation errors are displayed in TUI
```

## Development

### Building from Source

```bash
# Clone repository
git clone https://github.com/your-username/ssh-manager.git
cd ssh-manager

# Install dependencies
go mod download

# Run tests
go test -v ./...

# Build binary
go build -o ssh-manager

# Run locally
./ssh-manager
```

### Project Structure

```
ssh-manager/
├── internal/
│   ├── config/          # Configuration management
│   ├── ssh/             # SSH client implementation
│   ├── tui/             # Terminal UI components
│   └── utils/           # Utility functions
├── cmd/                 # Command definitions (future)
├── docs/                # Documentation
├── main.go              # Application entry point
├── go.mod               # Go module definition
└── README.md            # This file
```

### Testing

```bash
# Run all tests
go test -v ./...

# Run tests with coverage
go test -v ./... -cover

# Run specific package tests
go test -v ./internal/config
go test -v ./internal/ssh
go test -v ./internal/tui
```

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

### Code Style

- Follow Go conventions and best practices
- Use `gofmt` for code formatting
- Add tests for new functionality
- Update documentation for user-facing changes

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Lipgloss](https://github.com/charmbracelet/lipgloss) - Terminal styling
- [Go SSH](https://golang.org/x/crypto/ssh) - SSH client implementation

## Changelog

### v0.1.0 (Current)
- Initial release
- Basic SSH connection management
- TUI interface with server list, add, edit, delete
- Password encryption with AES-256-GCM
- Import/export functionality with conflict resolution
- Search and filtering capabilities
- Direct connection via command line
- Performance optimizations for CLI usage
- Backward compatibility for configuration files
- Comprehensive error handling and user guidance

## Roadmap

- [ ] Host key verification and management
- [ ] SSH connection multiplexing
- [ ] Configuration profiles and environments
- [ ] Plugin system for custom authentication
- [ ] Integration with cloud provider APIs
- [ ] SSH tunnel management
- [ ] Connection logging and audit trails
- [ ] Backup and sync across devices