package config

import (
	"os"
	"testing"
)

func TestServer_SetPassword(t *testing.T) {
	// Create a temporary directory for testing
	tempDir, err := os.MkdirTemp("", "ssh-manager-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Set up test environment
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	server := Server{
		Name: "test-server",
		Host: "example.com",
		Port: 22,
		User: "testuser",
	}

	testPassword := "test-password-123"

	// Test setting password with save enabled
	err = server.SetPassword(testPassword, true)
	if err != nil {
		t.Fatalf("Failed to set password: %v", err)
	}

	if !server.SavePassword {
		t.Fatal("SavePassword should be true")
	}

	if server.EncryptedPassword == "" {
		t.Fatal("EncryptedPassword should not be empty")
	}

	if server.Password != "" {
		t.Fatal("Password should be cleared after encryption")
	}

	// Test getting password
	retrievedPassword, err := server.GetPassword()
	if err != nil {
		t.Fatalf("Failed to get password: %v", err)
	}

	if retrievedPassword != testPassword {
		t.Fatalf("Retrieved password doesn't match. Expected: %s, Got: %s", testPassword, retrievedPassword)
	}
}

func TestServer_SetPasswordNoSave(t *testing.T) {
	server := Server{
		Name: "test-server",
		Host: "example.com",
		Port: 22,
		User: "testuser",
	}

	testPassword := "test-password-456"

	// Test setting password with save disabled
	err := server.SetPassword(testPassword, false)
	if err != nil {
		t.Fatalf("Failed to set password: %v", err)
	}

	if server.SavePassword {
		t.Fatal("SavePassword should be false")
	}

	if server.EncryptedPassword != "" {
		t.Fatal("EncryptedPassword should be empty when not saving")
	}

	if server.Password != "" {
		t.Fatal("Password should be empty when not saving")
	}
}

func TestServer_HasPassword(t *testing.T) {
	// Create a temporary directory for testing
	tempDir, err := os.MkdirTemp("", "ssh-manager-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Set up test environment
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	server := Server{
		Name: "test-server",
		Host: "example.com",
		Port: 22,
		User: "testuser",
	}

	// Initially should not have password
	if server.HasPassword() {
		t.Fatal("Should not have password initially")
	}

	// After setting encrypted password
	err = server.SetPassword("test-password", true)
	if err != nil {
		t.Fatalf("Failed to set password: %v", err)
	}

	if !server.HasPassword() {
		t.Fatal("Should have password after setting encrypted password")
	}

	// Test with plaintext password (backward compatibility)
	server2 := Server{
		Name:     "test-server-2",
		Host:     "example.com",
		Port:     22,
		User:     "testuser",
		Password: "plaintext-password",
	}

	if !server2.HasPassword() {
		t.Fatal("Should have password with plaintext password")
	}
}

func TestServer_ClearPassword(t *testing.T) {
	// Create a temporary directory for testing
	tempDir, err := os.MkdirTemp("", "ssh-manager-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Set up test environment
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	server := Server{
		Name: "test-server",
		Host: "example.com",
		Port: 22,
		User: "testuser",
	}

	// Set password
	err = server.SetPassword("test-password", true)
	if err != nil {
		t.Fatalf("Failed to set password: %v", err)
	}

	// Verify password is set
	if !server.HasPassword() {
		t.Fatal("Should have password after setting")
	}

	// Clear password
	server.ClearPassword()

	// Verify password is cleared
	if server.HasPassword() {
		t.Fatal("Should not have password after clearing")
	}

	if server.Password != "" {
		t.Fatal("Password should be empty after clearing")
	}

	if server.EncryptedPassword != "" {
		t.Fatal("EncryptedPassword should be empty after clearing")
	}

	if server.SavePassword {
		t.Fatal("SavePassword should be false after clearing")
	}
}

func TestServer_MigratePassword(t *testing.T) {
	// Create a temporary directory for testing
	tempDir, err := os.MkdirTemp("", "ssh-manager-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Set up test environment
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	server := Server{
		Name:     "test-server",
		Host:     "example.com",
		Port:     22,
		User:     "testuser",
		Password: "plaintext-password", // Old plaintext password
	}

	// Migrate password
	err = server.MigratePassword()
	if err != nil {
		t.Fatalf("Failed to migrate password: %v", err)
	}

	// Verify migration
	if server.Password != "" {
		t.Fatal("Password should be cleared after migration")
	}

	if server.EncryptedPassword == "" {
		t.Fatal("EncryptedPassword should be set after migration")
	}

	if !server.SavePassword {
		t.Fatal("SavePassword should be true after migration")
	}

	// Verify password can be retrieved
	retrievedPassword, err := server.GetPassword()
	if err != nil {
		t.Fatalf("Failed to get migrated password: %v", err)
	}

	if retrievedPassword != "plaintext-password" {
		t.Fatalf("Migrated password doesn't match. Expected: plaintext-password, Got: %s", retrievedPassword)
	}
}

func TestServer_GetPasswordBackwardCompatibility(t *testing.T) {
	server := Server{
		Name:     "test-server",
		Host:     "example.com",
		Port:     22,
		User:     "testuser",
		Password: "plaintext-password", // Old plaintext password
	}

	// Should be able to get plaintext password
	password, err := server.GetPassword()
	if err != nil {
		t.Fatalf("Failed to get plaintext password: %v", err)
	}

	if password != "plaintext-password" {
		t.Fatalf("Password doesn't match. Expected: plaintext-password, Got: %s", password)
	}
}