# Changelog

All notable changes to SSH Manager CLI will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0] - 2024-01-XX

### Added
- **Core SSH Connection Management**
  - Interactive TUI for server management with Bubble Tea framework
  - Direct command-line connection to servers by name
  - Support for SSH key and password authentication
  - Real-time connection progress and status reporting

- **Server Configuration**
  - Add, edit, and delete server configurations through TUI
  - Form validation with comprehensive error messages
  - Support for custom SSH ports and connection parameters
  - Server name validation and duplicate prevention

- **Security Features**
  - AES-256-GCM encryption for stored passwords
  - Master key derivation using PBKDF2 with random salt
  - Secure file permissions (700 for directory, 600 for config)
  - Password migration from plaintext to encrypted storage

- **Search and Navigation**
  - Real-time server search and filtering
  - Case-insensitive search across server names, hosts, and users
  - Keyboard navigation with Vim-style shortcuts (j/k)
  - Search highlighting and result navigation

- **Import/Export Functionality**
  - JSON-based configuration export with metadata
  - Intelligent import with conflict resolution strategies
  - Support for skip, overwrite, and rename conflict handling
  - Batch operations for team configuration sharing

- **Performance Optimizations**
  - CLI-specific memory management with 50MB limit
  - Aggressive garbage collection (50% GC target)
  - Connection pooling for improved performance
  - Render throttling at 60 FPS for smooth UI

- **Backward Compatibility**
  - Legacy configuration format support
  - Automatic migration of old field names (username → user)
  - Version tracking in configuration files
  - Graceful handling of corrupted configurations

- **Comprehensive Error Handling**
  - Detailed SSH connection error messages
  - Network troubleshooting suggestions
  - Configuration validation with helpful hints
  - User-friendly error reporting throughout the application

- **Documentation and Help**
  - Comprehensive README with installation and usage instructions
  - Detailed usage guide with examples and best practices
  - In-app help system with keyboard shortcut reference
  - Troubleshooting guide for common issues

### Technical Implementation
- **Architecture**: Modular design with separate packages for config, SSH, TUI, and utilities
- **Testing**: Comprehensive test suite with 60%+ code coverage
- **Integration Tests**: Full end-to-end testing of all major workflows
- **Memory Management**: Optimized for CLI usage with automatic cleanup
- **Cross-Platform**: Support for macOS, Linux, and Windows

### Dependencies
- `github.com/charmbracelet/bubbletea` - TUI framework
- `github.com/charmbracelet/lipgloss` - Terminal styling
- `golang.org/x/crypto/ssh` - SSH client implementation
- `golang.org/x/term` - Terminal utilities

### Configuration
- **Config Location**: `~/.ssh-manager/config.json`
- **Supported Auth**: SSH keys (RSA, ECDSA, Ed25519), passwords, interactive
- **File Format**: JSON with version information for future compatibility

### Security
- **Encryption**: AES-256-GCM for password storage
- **Key Management**: System-specific master key derivation
- **File Permissions**: Secure defaults (700/600)
- **SSH Security**: Support for various key types and authentication methods

### Performance Metrics
- **Memory Usage**: ~1-2MB typical usage, 50MB hard limit
- **Startup Time**: <100ms for typical configurations
- **Connection Time**: Optimized SSH client with progress reporting
- **UI Responsiveness**: 60 FPS render throttling for smooth experience

### Known Limitations
- Host key verification currently disabled (planned for future release)
- SSH connection multiplexing not yet implemented
- No built-in SSH tunnel management
- Limited to single SSH session per connection

### Future Roadmap
- Host key verification and management
- SSH connection multiplexing and session reuse
- Configuration profiles and environments
- Plugin system for custom authentication methods
- Cloud provider API integration
- SSH tunnel and port forwarding management
- Connection logging and audit trails
- Cross-device configuration synchronization

## Development

### Build Requirements
- Go 1.21 or later
- Terminal with ANSI color support
- SSH client for external connections

### Testing
```bash
# Run all tests
go test -v ./...

# Run with coverage
go test -v ./... -cover

# Run integration tests
go test -v ./integration_test.go

# Run benchmarks
go test -bench=. -benchmem ./integration_test.go
```

### Contributing
1. Fork the repository
2. Create a feature branch
3. Add tests for new functionality
4. Ensure all tests pass
5. Update documentation as needed
6. Submit a pull request

### License
MIT License - see LICENSE file for details