package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"ssh-manager/internal/config"
	"ssh-manager/internal/ssh"
	"ssh-manager/internal/tui"
	"ssh-manager/internal/utils"
	"strings"
	"time"
)

const Version = "0.1.0"

func main() {
	// Apply performance optimizations for CLI usage
	utils.OptimizeForCLI()
	
	// Handle version flag
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "-v") {
		fmt.Printf("SSH Manager CLI v%s\n", Version)
		return
	}
	
	// Handle help flag
	if len(os.Args) > 1 && (os.Args[1] == "--help" || os.Args[1] == "-h") {
		showHelp()
		return
	}
	
	// Handle commands
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "import":
			handleImport()
			return
		case "export":
			handleExport()
			return
		case "add":
			fmt.Println("Interactive add feature will be implemented in later tasks")
			return
		default:
			// Handle direct server connection
			serverName := os.Args[1]
			handleDirectConnection(serverName)
			return
		}
	}
	
	// Start TUI interface
	startTUI()
}

func showHelp() {
	fmt.Printf("SSH Manager CLI v%s\n", Version)
	fmt.Println("A modern, secure SSH connection manager with TUI interface")
	fmt.Println("")
	fmt.Println("USAGE:")
	fmt.Println("  ssh-manager                    Start interactive TUI interface")
	fmt.Println("  ssh-manager <server-name>      Connect directly to server")
	fmt.Println("  ssh-manager add                Add new server interactively")
	fmt.Println("  ssh-manager import <file>      Import server configurations")
	fmt.Println("  ssh-manager export <file>      Export server configurations")
	fmt.Println("")
	fmt.Println("OPTIONS:")
	fmt.Println("  -h, --help                     Show this help message")
	fmt.Println("  -v, --version                  Show version information")
	fmt.Println("")
	fmt.Println("AUTHENTICATION:")
	fmt.Println("  SSH Manager supports multiple authentication methods:")
	fmt.Println("  • SSH Key Authentication (recommended)")
	fmt.Println("  • Password Authentication (encrypted storage)")
	fmt.Println("  • Interactive Authentication (prompt on connect)")
	fmt.Println("")
	fmt.Println("IMPORT/EXPORT:")
	fmt.Println("  Import supports intelligent conflict resolution:")
	fmt.Println("    - Skip: Keep existing servers (default)")
	fmt.Println("    - Overwrite: Replace existing servers")
	fmt.Println("    - Rename: Add suffix to conflicting names")
	fmt.Println("")
	fmt.Println("  Export creates JSON files with all server configurations")
	fmt.Println("  Files are created with secure permissions (600)")
	fmt.Println("  Passwords are encrypted with AES-256-GCM")
	fmt.Println("")
	fmt.Println("TUI KEYBOARD SHORTCUTS:")
	fmt.Println("  Navigation:")
	fmt.Println("    ↑/↓ or k/j                   Navigate server list")
	fmt.Println("    Enter                         Connect to selected server")
	fmt.Println("    / or Ctrl+F                   Search servers")
	fmt.Println("    ? or F1                       Show detailed help")
	fmt.Println("    q or Ctrl+C                   Quit application")
	fmt.Println("")
	fmt.Println("  Server Management:")
	fmt.Println("    a                             Add new server")
	fmt.Println("    e                             Edit selected server")
	fmt.Println("    d                             Delete selected server")
	fmt.Println("")
	fmt.Println("  Form Editing:")
	fmt.Println("    Tab/↑↓                        Navigate form fields")
	fmt.Println("    Space                         Toggle checkboxes")
	fmt.Println("    Enter/Ctrl+S                  Save changes")
	fmt.Println("    Ctrl+R                        Reset form")
	fmt.Println("    Esc                           Cancel")
	fmt.Println("")
	fmt.Println("CONFIGURATION:")
	fmt.Println("  Config file: ~/.ssh-manager/config.json")
	fmt.Println("  SSH keys:    ~/.ssh/id_rsa, ~/.ssh/id_ed25519")
	fmt.Println("")
	fmt.Println("EXAMPLES:")
	fmt.Println("  ssh-manager                   # Start TUI")
	fmt.Println("  ssh-manager prod-web          # Connect to 'prod-web' server")
	fmt.Println("  ssh-manager export backup.json  # Export all configs")
	fmt.Println("  ssh-manager import servers.json # Import configs")
	fmt.Println("")
	fmt.Println("For more help, start the TUI and press '?' or F1")
}

func handleImport() {
	if len(os.Args) < 3 {
		fmt.Println("❌ Error: Import file path is required")
		fmt.Println("")
		fmt.Println("Usage: ssh-manager import <file>")
		fmt.Println("")
		fmt.Println("Examples:")
		fmt.Println("  ssh-manager import servers.json")
		fmt.Println("  ssh-manager import ~/backups/ssh-config.json")
		fmt.Println("")
		fmt.Println("💡 Tip: Use 'ssh-manager export <file>' to create backup files")
		os.Exit(1)
	}

	importPath := os.Args[2]
	
	// Check if import file exists
	if _, err := os.Stat(importPath); os.IsNotExist(err) {
		fmt.Printf("❌ Error: Import file '%s' does not exist\n", importPath)
		fmt.Println("")
		fmt.Println("💡 Troubleshooting:")
		fmt.Println("  • Check the file path is correct")
		fmt.Println("  • Ensure you have read permissions")
		fmt.Println("  • Use absolute path if relative path fails")
		fmt.Println("")
		fmt.Printf("📁 Current directory: %s\n", getCurrentDir())
		os.Exit(1)
	}

	// Check file permissions
	if fileInfo, err := os.Stat(importPath); err == nil {
		if fileInfo.Mode().Perm()&0400 == 0 {
			fmt.Printf("❌ Error: No read permission for file '%s'\n", importPath)
			fmt.Println("💡 Try: chmod 644 " + importPath)
			os.Exit(1)
		}
	}

	fmt.Printf("📥 Importing server configurations from: %s\n", importPath)

	// Initialize config manager
	configManager, err := config.NewDefaultConfigManager()
	if err != nil {
		fmt.Printf("❌ Error creating config manager: %v\n", err)
		fmt.Println("")
		fmt.Println("💡 This might be a permissions issue with the config directory")
		fmt.Println("   Try: mkdir -p ~/.ssh-manager && chmod 700 ~/.ssh-manager")
		os.Exit(1)
	}

	// First, try to import with skip resolution to detect conflicts
	result, err := configManager.ImportConfig(importPath, config.ConflictSkip)
	if err != nil {
		fmt.Printf("❌ Error importing configuration: %v\n", err)
		fmt.Println("")
		fmt.Println("💡 Common issues:")
		fmt.Println("  • Invalid JSON format in import file")
		fmt.Println("  • Corrupted or incomplete file")
		fmt.Println("  • Insufficient permissions")
		fmt.Println("")
		fmt.Println("🔧 Try validating the JSON file with: cat " + importPath + " | jq .")
		os.Exit(1)
	}

	// If there are conflicts, ask user how to handle them
	if len(result.ConflictServers) > 0 {
		fmt.Printf("⚠️  Found %d conflicting server(s): %s\n", 
			len(result.ConflictServers), 
			strings.Join(result.ConflictServers, ", "))
		fmt.Println("")
		fmt.Println("🤔 How would you like to handle conflicts?")
		fmt.Println("   1. Skip conflicting servers (keep existing configurations)")
		fmt.Println("   2. Overwrite existing servers (replace with imported)")
		fmt.Println("   3. Rename conflicting servers (add suffix like '-imported')")
		fmt.Println("")
		fmt.Print("Enter your choice (1-3) [default: 1]: ")

		reader := bufio.NewReader(os.Stdin)
		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		var resolution config.ConflictResolution
		var resolutionName string
		
		switch choice {
		case "1", "":
			resolution = config.ConflictSkip
			resolutionName = "skip"
		case "2":
			resolution = config.ConflictOverwrite
			resolutionName = "overwrite"
		case "3":
			resolution = config.ConflictRename
			resolutionName = "rename"
		default:
			fmt.Printf("⚠️  Invalid choice '%s'. Using skip as default.\n", choice)
			resolution = config.ConflictSkip
			resolutionName = "skip"
		}

		fmt.Printf("🔄 Re-importing with '%s' resolution...\n", resolutionName)

		// Re-import with chosen resolution
		result, err = configManager.ImportConfig(importPath, resolution)
		if err != nil {
			fmt.Printf("❌ Error importing configuration: %v\n", err)
			os.Exit(1)
		}
	}

	// Display results with enhanced formatting
	fmt.Println("")
	fmt.Println("✅ Import completed successfully!")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Printf("📊 Total servers in import file: %d\n", result.TotalServers)
	fmt.Printf("➕ Added servers: %d\n", result.AddedServers)
	if result.SkippedServers > 0 {
		fmt.Printf("⏭️  Skipped servers: %d\n", result.SkippedServers)
	}
	if result.UpdatedServers > 0 {
		fmt.Printf("🔄 Updated servers: %d\n", result.UpdatedServers)
	}
	if result.RenamedServers > 0 {
		fmt.Printf("🏷️  Renamed servers: %d\n", result.RenamedServers)
	}
	fmt.Println("")
	fmt.Println("🚀 Ready to use! Run 'ssh-manager' to see your servers.")
}

func handleExport() {
	if len(os.Args) < 3 {
		fmt.Println("❌ Error: Export file path is required")
		fmt.Println("")
		fmt.Println("Usage: ssh-manager export <file>")
		fmt.Println("")
		fmt.Println("Examples:")
		fmt.Println("  ssh-manager export servers.json")
		fmt.Printf("  ssh-manager export ~/backups/ssh-backup-$(date +%%Y%%m%%d).json\n")
		fmt.Println("")
		fmt.Println("💡 Tip: Exported files contain encrypted passwords and can be safely shared")
		os.Exit(1)
	}

	exportPath := os.Args[2]
	
	// Check if export file already exists
	if _, err := os.Stat(exportPath); err == nil {
		fmt.Printf("⚠️  File '%s' already exists.\n", exportPath)
		fmt.Print("Do you want to overwrite it? (y/N): ")
		reader := bufio.NewReader(os.Stdin)
		response, _ := reader.ReadString('\n')
		response = strings.TrimSpace(strings.ToLower(response))
		
		if response != "y" && response != "yes" {
			fmt.Println("📋 Export cancelled. No changes made.")
			return
		}
	}

	// Check if we can write to the target directory
	dir := filepath.Dir(exportPath)
	if dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			fmt.Printf("❌ Error creating directory '%s': %v\n", dir, err)
			fmt.Println("💡 Try using a different path or check permissions")
			os.Exit(1)
		}
	}

	fmt.Printf("📤 Exporting server configurations to: %s\n", exportPath)

	// Initialize config manager
	configManager, err := config.NewDefaultConfigManager()
	if err != nil {
		fmt.Printf("❌ Error creating config manager: %v\n", err)
		fmt.Println("")
		fmt.Println("💡 This might be a permissions issue with the config directory")
		os.Exit(1)
	}

	// Export configuration
	result, err := configManager.ExportConfig(exportPath)
	if err != nil {
		fmt.Printf("❌ Error exporting configuration: %v\n", err)
		fmt.Println("")
		fmt.Println("💡 Common issues:")
		fmt.Println("  • Insufficient write permissions")
		fmt.Println("  • Disk space full")
		fmt.Println("  • Invalid file path")
		os.Exit(1)
	}

	// Display results with enhanced formatting
	fmt.Println("")
	fmt.Println("✅ Export completed successfully!")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Printf("📊 Exported servers: %d\n", result.ExportedServers)
	fmt.Printf("📁 File location: %s\n", result.FilePath)
	fmt.Printf("📏 File size: %d bytes\n", result.FileSize)
	
	// Get absolute path for display
	if absPath, err := filepath.Abs(exportPath); err == nil {
		fmt.Printf("🔗 Absolute path: %s\n", absPath)
	}
	
	// Security note
	fmt.Println("")
	fmt.Println("🔒 Security note: Passwords in the export file are encrypted")
	fmt.Println("   and can only be decrypted on this system.")
	fmt.Println("")
	fmt.Println("💡 To import on another system:")
	fmt.Printf("   ssh-manager import %s\n", filepath.Base(exportPath))
}

func getCurrentDir() string {
	if dir, err := os.Getwd(); err == nil {
		return dir
	}
	return "unknown"
}

func handleDirectConnection(serverName string) {
	fmt.Printf("🔍 Looking for server: %s\n", serverName)
	
	// Initialize config manager
	configManager, err := config.NewDefaultConfigManager()
	if err != nil {
		fmt.Printf("❌ Error creating config manager: %v\n", err)
		fmt.Println("")
		fmt.Println("💡 This might be a permissions issue with the config directory")
		fmt.Println("   Try: mkdir -p ~/.ssh-manager && chmod 700 ~/.ssh-manager")
		os.Exit(1)
	}
	
	// Load configuration
	cfg, err := configManager.Load()
	if err != nil {
		fmt.Printf("❌ Error loading configuration: %v\n", err)
		fmt.Println("")
		fmt.Println("💡 Configuration file may be corrupted or missing")
		fmt.Println("   Try running 'ssh-manager' to create a new configuration")
		os.Exit(1)
	}
	
	// Find the server
	server, err := cfg.FindServer(serverName)
	if err != nil {
		fmt.Printf("❌ Server '%s' not found in configuration\n", serverName)
		fmt.Println("")
		
		// Suggest similar server names
		if len(cfg.Servers) > 0 {
			fmt.Println("📋 Available servers:")
			for _, s := range cfg.Servers {
				fmt.Printf("   • %s (%s@%s:%d)\n", s.Name, s.User, s.Host, s.Port)
			}
			fmt.Println("")
			fmt.Println("💡 Use 'ssh-manager' to see all servers or 'ssh-manager add' to add a new one")
		} else {
			fmt.Println("💡 No servers configured. Use 'ssh-manager add' to add your first server")
		}
		os.Exit(1)
	}
	
	fmt.Printf("✅ Found server: %s (%s@%s:%d)\n", server.Name, server.User, server.Host, server.Port)
	
	// Validate server configuration
	if err := server.Validate(); err != nil {
		fmt.Printf("❌ Invalid server configuration: %v\n", err)
		fmt.Println("")
		fmt.Println("💡 Use 'ssh-manager' to edit the server configuration")
		os.Exit(1)
	}
	
	// Connect to the server
	fmt.Printf("🚀 Connecting to %s...\n", server.Name)
	
	if err := launchSSHConnection(*server); err != nil {
		fmt.Printf("❌ Connection failed: %v\n", err)
		os.Exit(1)
	}
	
	// After SSH session ends, automatically return to TUI
	fmt.Println("\n🔌 SSH session ended. Returning to SSH Manager...")
	startTUI()
}

func launchSSHConnection(server config.Server) error {
	// Always use Go SSH client for better password handling
	// This ensures stored passwords are used automatically
	if server.HasPassword() {
		return launchGoSSHConnection(server)
	}
	
	// Use external SSH command for key-only auth or interactive password
	return launchExternalSSHConnection(server)
}

func launchGoSSHConnection(server config.Server) error {
	fmt.Printf("🔐 Connecting with stored password...\n")
	
	// Create SSH client
	client := ssh.NewClient()
	defer client.Close()
	
	// Connect using stored password
	err := client.ConnectWithTimeout(server, 30*time.Second)
	if err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}
	
	fmt.Printf("✅ Connected successfully! Starting interactive session...\n\n")
	
	// Start interactive session
	return client.StartInteractiveSession()
}

func launchExternalSSHConnection(server config.Server) error {
	args := []string{
		"-o", "StrictHostKeyChecking=no",
		"-o", "UserKnownHostsFile=/dev/null",
		"-p", fmt.Sprintf("%d", server.Port),
	}
	
	// Add key file if specified
	if server.KeyPath != "" {
		// Expand tilde to home directory
		keyPath := server.KeyPath
		if strings.HasPrefix(keyPath, "~/") {
			homeDir, err := os.UserHomeDir()
			if err == nil {
				keyPath = strings.Replace(keyPath, "~", homeDir, 1)
			}
		}
		args = append(args, "-i", keyPath)
	}
	
	args = append(args, fmt.Sprintf("%s@%s", server.User, server.Host))
	cmd := exec.Command("ssh", args...)
	
	// Set up command I/O
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	
	// Run the SSH command
	return cmd.Run()
}

func startTUI() {
	// Initialize config manager with enhanced error handling
	configManager, err := config.NewDefaultConfigManager()
	if err != nil {
		fmt.Printf("❌ Error creating config manager: %v\n", err)
		fmt.Println("")
		fmt.Println("💡 Troubleshooting:")
		fmt.Println("  • Check if ~/.ssh-manager directory exists and is writable")
		fmt.Println("  • Try: mkdir -p ~/.ssh-manager && chmod 700 ~/.ssh-manager")
		fmt.Println("  • Ensure you have sufficient disk space")
		os.Exit(1)
	}
	
	// Load configuration with enhanced error handling
	cfg, err := configManager.Load()
	if err != nil {
		fmt.Printf("❌ Error loading configuration: %v\n", err)
		fmt.Println("")
		fmt.Println("💡 Troubleshooting:")
		fmt.Println("  • Configuration file may be corrupted")
		fmt.Println("  • Try backing up and removing ~/.ssh-manager/config.json")
		fmt.Println("  • Check file permissions (should be 600)")
		os.Exit(1)
	}
	
	// Start TUI with config manager
	if err := tui.StartTUIWithManager(cfg, configManager); err != nil {
		fmt.Printf("❌ Error starting TUI: %v\n", err)
		fmt.Println("")
		fmt.Println("💡 This might be a terminal compatibility issue")
		fmt.Println("  • Try running in a different terminal")
		fmt.Println("  • Ensure your terminal supports ANSI colors")
		os.Exit(1)
	}
}