package ssh

import (
	"context"
	"errors"
	"fmt"
	"io/ioutil"
	"net"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/term"
	"ssh-manager/internal/config"
)

var (
	ErrConnectionFailed = errors.New("SSH connection failed")
	ErrAuthFailed      = errors.New("SSH authentication failed")
	ErrKeyNotFound     = errors.New("SSH key file not found")
	ErrInvalidKey      = errors.New("invalid SSH key format")
	ErrConnectionTimeout = errors.New("connection timeout")
	ErrPasswordRequired = errors.New("password required for authentication")
	ErrHostUnreachable = errors.New("host unreachable")
	ErrNetworkTimeout = errors.New("network timeout")
)

// ConnectionStatus represents the current connection status
type ConnectionStatus int

const (
	StatusIdle ConnectionStatus = iota
	StatusConnecting
	StatusAuthenticating
	StatusConnected
	StatusFailed
)

// ConnectionProgress represents connection progress information
type ConnectionProgress struct {
	Status  ConnectionStatus
	Message string
	Error   error
}

// PasswordPrompt is a function type for prompting passwords
type PasswordPrompt func(prompt string) (string, error)

// SSHClient interface defines the SSH client operations
type SSHClient interface {
	Connect(server config.Server) error
	ConnectWithTimeout(server config.Server, timeout time.Duration) error
	ConnectWithProgress(server config.Server, timeout time.Duration, progressChan chan<- ConnectionProgress) error
	TestConnection(server config.Server) error
	Close() error
	SetPasswordPrompt(prompt PasswordPrompt)
}

// Client implements the SSHClient interface
type Client struct {
	conn           *ssh.Client
	config         *ssh.ClientConfig
	passwordPrompt PasswordPrompt
}

// NewClient creates a new SSH client instance
func NewClient() *Client {
	return &Client{
		passwordPrompt: defaultPasswordPrompt,
	}
}

// SetPasswordPrompt sets a custom password prompt function
func (c *Client) SetPasswordPrompt(prompt PasswordPrompt) {
	c.passwordPrompt = prompt
}

// defaultPasswordPrompt is the default password prompt implementation
func defaultPasswordPrompt(prompt string) (string, error) {
	fmt.Print(prompt)
	password, err := term.ReadPassword(int(syscall.Stdin))
	fmt.Println() // Add newline after password input
	if err != nil {
		return "", fmt.Errorf("failed to read password: %w", err)
	}
	return string(password), nil
}

// Connect establishes an SSH connection to the specified server
func (c *Client) Connect(server config.Server) error {
	return c.ConnectWithTimeout(server, 30*time.Second)
}

// ConnectWithTimeout establishes an SSH connection with a specified timeout
func (c *Client) ConnectWithTimeout(server config.Server, timeout time.Duration) error {
	return c.ConnectWithProgress(server, timeout, nil)
}

// ConnectWithProgress establishes an SSH connection with progress reporting
func (c *Client) ConnectWithProgress(server config.Server, timeout time.Duration, progressChan chan<- ConnectionProgress) error {
	// Helper function to send progress updates
	sendProgress := func(status ConnectionStatus, message string, err error) {
		if progressChan != nil {
			select {
			case progressChan <- ConnectionProgress{Status: status, Message: message, Error: err}:
			default:
				// Don't block if channel is full
			}
		}
	}

	sendProgress(StatusConnecting, fmt.Sprintf("Connecting to %s:%d...", server.Host, server.Port), nil)

	// Validate server configuration
	if err := server.Validate(); err != nil {
		sendProgress(StatusFailed, "Invalid server configuration", err)
		return fmt.Errorf("invalid server configuration: %w", err)
	}

	// Create SSH client configuration
	clientConfig, err := c.createClientConfigWithProgress(server, timeout, sendProgress)
	if err != nil {
		sendProgress(StatusFailed, "Failed to create SSH configuration", err)
		return fmt.Errorf("failed to create SSH config: %w", err)
	}

	// Create connection address
	address := fmt.Sprintf("%s:%d", server.Host, server.Port)

	sendProgress(StatusAuthenticating, "Establishing connection...", nil)

	// Establish connection with timeout
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	conn, err := c.dialWithContext(ctx, "tcp", address, clientConfig)
	if err != nil {
		var errorMsg string
		var errorType error = ErrConnectionFailed

		if ctx.Err() == context.DeadlineExceeded {
			errorMsg = fmt.Sprintf("Connection timeout after %v", timeout)
			errorType = ErrConnectionTimeout
		} else if strings.Contains(err.Error(), "no route to host") {
			errorMsg = fmt.Sprintf("Host %s is unreachable", server.Host)
			errorType = ErrHostUnreachable
		} else if strings.Contains(err.Error(), "connection refused") {
			errorMsg = fmt.Sprintf("Connection refused by %s:%d", server.Host, server.Port)
		} else if strings.Contains(err.Error(), "timeout") {
			errorMsg = fmt.Sprintf("Network timeout connecting to %s:%d", server.Host, server.Port)
			errorType = ErrNetworkTimeout
		} else if strings.Contains(err.Error(), "authentication failed") {
			errorMsg = "Authentication failed - check username, password, or key"
			errorType = ErrAuthFailed
		} else {
			errorMsg = fmt.Sprintf("Connection failed: %v", err)
		}

		sendProgress(StatusFailed, errorMsg, errorType)
		return fmt.Errorf("%w: %s", errorType, errorMsg)
	}

	sendProgress(StatusConnected, fmt.Sprintf("Successfully connected to %s", server.Name), nil)
	c.conn = conn
	return nil
}

// TestConnection tests if a connection can be established to the server
func (c *Client) TestConnection(server config.Server) error {
	// Create a temporary client for testing
	testClient := NewClient()
	defer testClient.Close()

	// Try to connect with a shorter timeout for testing
	err := testClient.ConnectWithTimeout(server, 10*time.Second)
	if err != nil {
		return err
	}

	return nil
}

// Close closes the SSH connection
func (c *Client) Close() error {
	if c.conn != nil {
		err := c.conn.Close()
		c.conn = nil
		return err
	}
	return nil
}

// createClientConfig creates an SSH client configuration based on server settings
func (c *Client) createClientConfig(server config.Server, timeout time.Duration) (*ssh.ClientConfig, error) {
	return c.createClientConfigWithProgress(server, timeout, nil)
}

// createClientConfigWithProgress creates an SSH client configuration with progress reporting
func (c *Client) createClientConfigWithProgress(server config.Server, timeout time.Duration, sendProgress func(ConnectionStatus, string, error)) (*ssh.ClientConfig, error) {
	var authMethods []ssh.AuthMethod

	// Add key-based authentication if key path is provided
	if server.KeyPath != "" {
		if sendProgress != nil {
			sendProgress(StatusAuthenticating, "Setting up key-based authentication...", nil)
		}
		keyAuth, err := c.createKeyAuthWithProgress(server.KeyPath, sendProgress)
		if err != nil {
			return nil, fmt.Errorf("failed to setup key authentication: %w", err)
		}
		authMethods = append(authMethods, keyAuth)
	}

	// Add password authentication if password is available
	if server.HasPassword() {
		if sendProgress != nil {
			sendProgress(StatusAuthenticating, "Using stored password authentication...", nil)
		}
		
		// Get the decrypted password
		password, err := server.GetPassword()
		if err != nil {
			if sendProgress != nil {
				sendProgress(StatusFailed, "Failed to decrypt stored password", err)
			}
			return nil, fmt.Errorf("failed to decrypt stored password: %w", err)
		}
		
		if password != "" {
			// Add password authentication method
			authMethods = append(authMethods, ssh.Password(password))
			
			// Also add password callback as fallback
			passwordAuth := ssh.PasswordCallback(func() (string, error) {
				return password, nil
			})
			authMethods = append(authMethods, passwordAuth)
		}
	}

	// Add interactive password authentication if no other methods available
	if len(authMethods) == 0 {
		if sendProgress != nil {
			sendProgress(StatusAuthenticating, "Setting up interactive password authentication...", nil)
		}
		
		// Create interactive password authentication
		passwordAuth := ssh.PasswordCallback(func() (string, error) {
			if c.passwordPrompt == nil {
				return "", ErrPasswordRequired
			}
			
			prompt := fmt.Sprintf("Password for %s@%s: ", server.User, server.Host)
			password, err := c.passwordPrompt(prompt)
			if err != nil {
				return "", fmt.Errorf("password prompt failed: %w", err)
			}
			return password, nil
		})
		
		authMethods = append(authMethods, passwordAuth)
	}

	// Add keyboard-interactive authentication as fallback
	keyboardAuth := ssh.KeyboardInteractive(func(user, instruction string, questions []string, echos []bool) ([]string, error) {
		if c.passwordPrompt == nil {
			return nil, ErrPasswordRequired
		}
		
		answers := make([]string, len(questions))
		for i, question := range questions {
			if strings.Contains(strings.ToLower(question), "password") {
				answer, err := c.passwordPrompt(question + " ")
				if err != nil {
					return nil, fmt.Errorf("keyboard-interactive prompt failed: %w", err)
				}
				answers[i] = answer
			} else {
				// For non-password questions, we'll need user input
				fmt.Print(question + " ")
				var answer string
				fmt.Scanln(&answer)
				answers[i] = answer
			}
		}
		return answers, nil
	})
	
	authMethods = append(authMethods, keyboardAuth)

	config := &ssh.ClientConfig{
		User:            server.User,
		Auth:            authMethods,
		Timeout:         timeout,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), // TODO: Implement proper host key verification
	}

	return config, nil
}

// createKeyAuth creates SSH key-based authentication
func (c *Client) createKeyAuth(keyPath string) (ssh.AuthMethod, error) {
	return c.createKeyAuthWithProgress(keyPath, nil)
}

// createKeyAuthWithProgress creates SSH key-based authentication with progress reporting
func (c *Client) createKeyAuthWithProgress(keyPath string, sendProgress func(ConnectionStatus, string, error)) (ssh.AuthMethod, error) {
	// Expand tilde to home directory
	if strings.HasPrefix(keyPath, "~/") {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("failed to get home directory: %w", err)
		}
		keyPath = filepath.Join(homeDir, keyPath[2:])
	}

	if sendProgress != nil {
		sendProgress(StatusAuthenticating, fmt.Sprintf("Loading SSH key from %s...", keyPath), nil)
	}

	// Check if key file exists
	if _, err := os.Stat(keyPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("%w: %s", ErrKeyNotFound, keyPath)
	}

	// Read the private key file
	keyBytes, err := ioutil.ReadFile(keyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read key file %s: %w", keyPath, err)
	}

	// Try to parse the private key without passphrase first
	signer, err := ssh.ParsePrivateKey(keyBytes)
	if err != nil {
		// If parsing fails, it might be encrypted - try with passphrase
		if strings.Contains(err.Error(), "encrypted") || strings.Contains(err.Error(), "passphrase") {
			if c.passwordPrompt == nil {
				return nil, fmt.Errorf("%w: key is encrypted but no password prompt available", ErrInvalidKey)
			}
			
			if sendProgress != nil {
				sendProgress(StatusAuthenticating, "SSH key is encrypted, requesting passphrase...", nil)
			}
			
			prompt := fmt.Sprintf("Enter passphrase for key '%s': ", keyPath)
			passphrase, promptErr := c.passwordPrompt(prompt)
			if promptErr != nil {
				return nil, fmt.Errorf("failed to get key passphrase: %w", promptErr)
			}
			
			// Try parsing with passphrase
			signer, err = ssh.ParsePrivateKeyWithPassphrase(keyBytes, []byte(passphrase))
			if err != nil {
				return nil, fmt.Errorf("%w: failed to parse encrypted key %s: %v", ErrInvalidKey, keyPath, err)
			}
		} else {
			return nil, fmt.Errorf("%w: failed to parse key %s: %v", ErrInvalidKey, keyPath, err)
		}
	}

	if sendProgress != nil {
		sendProgress(StatusAuthenticating, "SSH key loaded successfully", nil)
	}

	return ssh.PublicKeys(signer), nil
}

// dialWithContext establishes a connection with context support for timeout
func (c *Client) dialWithContext(ctx context.Context, network, address string, config *ssh.ClientConfig) (*ssh.Client, error) {
	// Create a dialer with context
	dialer := &net.Dialer{}
	
	// Establish TCP connection with context
	conn, err := dialer.DialContext(ctx, network, address)
	if err != nil {
		return nil, err
	}

	// Create SSH connection over the TCP connection
	sshConn, chans, reqs, err := ssh.NewClientConn(conn, address, config)
	if err != nil {
		conn.Close()
		return nil, err
	}

	// Create SSH client
	return ssh.NewClient(sshConn, chans, reqs), nil
}

// GetConnection returns the underlying SSH connection (for advanced usage)
func (c *Client) GetConnection() *ssh.Client {
	return c.conn
}

// StartInteractiveSession starts an interactive SSH session
func (c *Client) StartInteractiveSession() error {
	if c.conn == nil {
		return fmt.Errorf("not connected to SSH server")
	}

	// Create a new session
	session, err := c.conn.NewSession()
	if err != nil {
		return fmt.Errorf("failed to create SSH session: %w", err)
	}
	defer session.Close()

	// Set up terminal modes
	modes := ssh.TerminalModes{
		ssh.ECHO:          1,     // enable echoing
		ssh.TTY_OP_ISPEED: 14400, // input speed = 14.4kbaud
		ssh.TTY_OP_OSPEED: 14400, // output speed = 14.4kbaud
	}

	// Get terminal size
	width, height := 80, 24
	if term.IsTerminal(int(os.Stdin.Fd())) {
		if w, h, err := term.GetSize(int(os.Stdin.Fd())); err == nil {
			width, height = w, h
		}
	}

	// Request a pseudo terminal
	if err := session.RequestPty("xterm-256color", height, width, modes); err != nil {
		return fmt.Errorf("failed to request pseudo terminal: %w", err)
	}

	// Set up session I/O
	session.Stdin = os.Stdin
	session.Stdout = os.Stdout
	session.Stderr = os.Stderr

	// Start shell
	if err := session.Shell(); err != nil {
		return fmt.Errorf("failed to start shell: %w", err)
	}

	// Wait for session to complete
	return session.Wait()
}