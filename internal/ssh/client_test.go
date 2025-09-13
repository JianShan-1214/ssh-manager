package ssh

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"io/ioutil"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
	"ssh-manager/internal/config"
)

// Mock SSH server for testing
type mockSSHServer struct {
	listener net.Listener
	config   *ssh.ServerConfig
	running  bool
}

func newMockSSHServer() (*mockSSHServer, error) {
	// Generate a temporary host key
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, err
	}

	signer, err := ssh.NewSignerFromKey(privateKey)
	if err != nil {
		return nil, err
	}

	config := &ssh.ServerConfig{
		PasswordCallback: func(c ssh.ConnMetadata, pass []byte) (*ssh.Permissions, error) {
			if c.User() == "testuser" && string(pass) == "testpass" {
				return nil, nil
			}
			return nil, fmt.Errorf("password rejected for %q", c.User())
		},
		PublicKeyCallback: func(c ssh.ConnMetadata, pubKey ssh.PublicKey) (*ssh.Permissions, error) {
			if c.User() == "testuser" {
				return nil, nil
			}
			return nil, fmt.Errorf("unknown public key for %q", c.User())
		},
	}
	config.AddHostKey(signer)

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}

	server := &mockSSHServer{
		listener: listener,
		config:   config,
		running:  false,
	}

	return server, nil
}

func (s *mockSSHServer) start() {
	s.running = true
	go func() {
		for s.running {
			conn, err := s.listener.Accept()
			if err != nil {
				if s.running {
					continue
				}
				return
			}

			go func(conn net.Conn) {
				defer conn.Close()
				_, _, _, err := ssh.NewServerConn(conn, s.config)
				if err != nil {
					return
				}
				// Keep connection alive for a short time
				time.Sleep(100 * time.Millisecond)
			}(conn)
		}
	}()
}

func (s *mockSSHServer) stop() {
	s.running = false
	if s.listener != nil {
		s.listener.Close()
	}
}

func (s *mockSSHServer) address() string {
	return s.listener.Addr().String()
}

func (s *mockSSHServer) port() int {
	_, portStr, _ := net.SplitHostPort(s.address())
	port := 0
	fmt.Sscanf(portStr, "%d", &port)
	return port
}

// Helper function to create a temporary SSH key pair
func createTempKeyPair(t *testing.T) (string, string) {
	// Generate private key
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("Failed to generate private key: %v", err)
	}

	// Encode private key to PEM
	privateKeyPEM := &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	}

	// Create temporary directory
	tempDir, err := ioutil.TempDir("", "ssh-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}

	// Write private key
	privateKeyPath := filepath.Join(tempDir, "id_rsa")
	privateKeyFile, err := os.Create(privateKeyPath)
	if err != nil {
		t.Fatalf("Failed to create private key file: %v", err)
	}
	defer privateKeyFile.Close()

	if err := pem.Encode(privateKeyFile, privateKeyPEM); err != nil {
		t.Fatalf("Failed to write private key: %v", err)
	}

	// Set proper permissions
	if err := os.Chmod(privateKeyPath, 0600); err != nil {
		t.Fatalf("Failed to set key permissions: %v", err)
	}

	// Generate public key
	publicKey, err := ssh.NewPublicKey(&privateKey.PublicKey)
	if err != nil {
		t.Fatalf("Failed to generate public key: %v", err)
	}

	// Write public key
	publicKeyPath := filepath.Join(tempDir, "id_rsa.pub")
	publicKeyData := ssh.MarshalAuthorizedKey(publicKey)
	if err := ioutil.WriteFile(publicKeyPath, publicKeyData, 0644); err != nil {
		t.Fatalf("Failed to write public key: %v", err)
	}

	return privateKeyPath, tempDir
}

func TestNewClient(t *testing.T) {
	client := NewClient()
	if client == nil {
		t.Fatal("NewClient() returned nil")
	}
	if client.conn != nil {
		t.Error("New client should not have an active connection")
	}
}

func TestClient_Connect_InvalidServer(t *testing.T) {
	client := NewClient()
	defer client.Close()

	// Test with invalid server configuration
	invalidServer := config.Server{
		Name: "",
		Host: "",
		Port: 0,
		User: "",
	}

	err := client.Connect(invalidServer)
	if err == nil {
		t.Error("Expected error for invalid server configuration")
	}
}

func TestClient_Connect_NonExistentHost(t *testing.T) {
	client := NewClient()
	defer client.Close()

	server := config.Server{
		Name:     "test",
		Host:     "nonexistent.example.com",
		Port:     22,
		User:     "testuser",
		Password: "testpass",
	}

	err := client.ConnectWithTimeout(server, 1*time.Second)
	if err == nil {
		t.Error("Expected connection error for non-existent host")
	}
}

func TestClient_Connect_WithPassword(t *testing.T) {
	// Start mock SSH server
	mockServer, err := newMockSSHServer()
	if err != nil {
		t.Fatalf("Failed to create mock server: %v", err)
	}
	defer mockServer.stop()

	mockServer.start()
	time.Sleep(100 * time.Millisecond) // Give server time to start

	client := NewClient()
	defer client.Close()

	server := config.Server{
		Name:     "test",
		Host:     "127.0.0.1",
		Port:     mockServer.port(),
		User:     "testuser",
		Password: "testpass",
	}

	err = client.ConnectWithTimeout(server, 5*time.Second)
	if err != nil {
		t.Errorf("Expected successful connection, got error: %v", err)
	}

	if client.conn == nil {
		t.Error("Client connection should not be nil after successful connect")
	}
}

func TestClient_Connect_WithKey(t *testing.T) {
	// Create temporary key pair
	privateKeyPath, tempDir := createTempKeyPair(t)
	defer os.RemoveAll(tempDir)

	// Start mock SSH server
	mockServer, err := newMockSSHServer()
	if err != nil {
		t.Fatalf("Failed to create mock server: %v", err)
	}
	defer mockServer.stop()

	mockServer.start()
	time.Sleep(100 * time.Millisecond)

	client := NewClient()
	defer client.Close()

	server := config.Server{
		Name:    "test",
		Host:    "127.0.0.1",
		Port:    mockServer.port(),
		User:    "testuser",
		KeyPath: privateKeyPath,
	}

	err = client.ConnectWithTimeout(server, 5*time.Second)
	if err != nil {
		t.Errorf("Expected successful connection with key, got error: %v", err)
	}
}

func TestClient_Connect_InvalidKey(t *testing.T) {
	client := NewClient()
	defer client.Close()

	server := config.Server{
		Name:    "test",
		Host:    "127.0.0.1",
		Port:    22,
		User:    "testuser",
		KeyPath: "/nonexistent/key/path",
	}

	err := client.Connect(server)
	if err == nil {
		t.Error("Expected error for non-existent key file")
	}

	if !errors.Is(err, ErrKeyNotFound) {
		t.Errorf("Expected ErrKeyNotFound, got: %v", err)
	}
}

func TestClient_Connect_Timeout(t *testing.T) {
	client := NewClient()
	defer client.Close()

	// Use a non-routable IP to simulate timeout
	server := config.Server{
		Name:     "test",
		Host:     "10.255.255.1", // Non-routable IP
		Port:     22,
		User:     "testuser",
		Password: "testpass",
	}

	err := client.ConnectWithTimeout(server, 1*time.Second)
	if err == nil {
		t.Error("Expected timeout error")
	}

	if !errors.Is(err, ErrConnectionTimeout) {
		t.Errorf("Expected ErrConnectionTimeout, got: %v", err)
	}
}

func TestClient_TestConnection(t *testing.T) {
	// Start mock SSH server
	mockServer, err := newMockSSHServer()
	if err != nil {
		t.Fatalf("Failed to create mock server: %v", err)
	}
	defer mockServer.stop()

	mockServer.start()
	time.Sleep(100 * time.Millisecond)

	client := NewClient()

	server := config.Server{
		Name:     "test",
		Host:     "127.0.0.1",
		Port:     mockServer.port(),
		User:     "testuser",
		Password: "testpass",
	}

	err = client.TestConnection(server)
	if err != nil {
		t.Errorf("Expected successful test connection, got error: %v", err)
	}

	// Original client should not have an active connection after test
	if client.conn != nil {
		t.Error("Original client should not have connection after test")
	}
}

func TestClient_Close(t *testing.T) {
	client := NewClient()

	// Test closing when no connection exists
	err := client.Close()
	if err != nil {
		t.Errorf("Close() should not error when no connection exists: %v", err)
	}

	// Test closing with active connection would require a real connection
	// which is complex to set up in unit tests
}

func TestClient_CreateKeyAuth_TildeExpansion(t *testing.T) {
	client := NewClient()

	// Create a temporary key in home directory
	homeDir, err := os.UserHomeDir()
	if err != nil {
		t.Skipf("Cannot get home directory: %v", err)
	}

	// Create temporary key file in home directory
	tempKeyPath := filepath.Join(homeDir, ".ssh_test_key")
	privateKeyPath, tempDir := createTempKeyPair(t)
	defer os.RemoveAll(tempDir)

	// Copy the key to home directory
	keyData, err := ioutil.ReadFile(privateKeyPath)
	if err != nil {
		t.Fatalf("Failed to read temp key: %v", err)
	}

	if err := ioutil.WriteFile(tempKeyPath, keyData, 0600); err != nil {
		t.Fatalf("Failed to write key to home dir: %v", err)
	}
	defer os.Remove(tempKeyPath)

	// Test tilde expansion
	auth, err := client.createKeyAuth("~/.ssh_test_key")
	if err != nil {
		t.Errorf("Failed to create key auth with tilde path: %v", err)
	}

	if auth == nil {
		t.Error("Key auth should not be nil")
	}
}

func TestClient_CreateClientConfig(t *testing.T) {
	client := NewClient()

	server := config.Server{
		Name:     "test",
		Host:     "example.com",
		Port:     22,
		User:     "testuser",
		Password: "testpass",
	}

	config, err := client.createClientConfig(server, 30*time.Second)
	if err != nil {
		t.Errorf("Failed to create client config: %v", err)
	}

	if config.User != "testuser" {
		t.Errorf("Expected user 'testuser', got '%s'", config.User)
	}

	if config.Timeout != 30*time.Second {
		t.Errorf("Expected timeout 30s, got %v", config.Timeout)
	}

	if len(config.Auth) == 0 {
		t.Error("Expected at least one auth method")
	}
}

func TestClient_CreateClientConfig_NoAuth(t *testing.T) {
	client := NewClient()

	server := config.Server{
		Name: "test",
		Host: "example.com",
		Port: 22,
		User: "testuser",
		// No password or key path - should use interactive authentication
	}

	config, err := client.createClientConfig(server, 30*time.Second)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	
	// Should have authentication methods (interactive password + keyboard-interactive)
	if len(config.Auth) == 0 {
		t.Error("Expected authentication methods to be available for interactive auth")
	}
}