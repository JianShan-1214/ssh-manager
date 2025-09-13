package utils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPasswordManager_EncryptDecrypt(t *testing.T) {
	// Create a temporary directory for testing
	tempDir, err := os.MkdirTemp("", "ssh-manager-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create password manager with custom key path
	pm := &PasswordManager{
		masterKeyPath: filepath.Join(tempDir, "master.key"),
	}

	testPassword := "test-password-123"

	// Test encryption
	encrypted, err := pm.EncryptPassword(testPassword)
	if err != nil {
		t.Fatalf("Failed to encrypt password: %v", err)
	}

	if encrypted == "" {
		t.Fatal("Encrypted password should not be empty")
	}

	if encrypted == testPassword {
		t.Fatal("Encrypted password should not be the same as plaintext")
	}

	// Test decryption
	decrypted, err := pm.DecryptPassword(encrypted)
	if err != nil {
		t.Fatalf("Failed to decrypt password: %v", err)
	}

	if decrypted != testPassword {
		t.Fatalf("Decrypted password doesn't match original. Expected: %s, Got: %s", testPassword, decrypted)
	}
}

func TestPasswordManager_EmptyPassword(t *testing.T) {
	// Create a temporary directory for testing
	tempDir, err := os.MkdirTemp("", "ssh-manager-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create password manager with custom key path
	pm := &PasswordManager{
		masterKeyPath: filepath.Join(tempDir, "master.key"),
	}

	// Test empty password encryption
	encrypted, err := pm.EncryptPassword("")
	if err != nil {
		t.Fatalf("Failed to encrypt empty password: %v", err)
	}

	if encrypted != "" {
		t.Fatal("Encrypted empty password should be empty")
	}

	// Test empty password decryption
	decrypted, err := pm.DecryptPassword("")
	if err != nil {
		t.Fatalf("Failed to decrypt empty password: %v", err)
	}

	if decrypted != "" {
		t.Fatal("Decrypted empty password should be empty")
	}
}

func TestPasswordManager_MasterKeyPersistence(t *testing.T) {
	// Create a temporary directory for testing
	tempDir, err := os.MkdirTemp("", "ssh-manager-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	keyPath := filepath.Join(tempDir, "master.key")

	// Create first password manager instance
	pm1 := &PasswordManager{masterKeyPath: keyPath}
	
	testPassword := "test-password-456"
	encrypted, err := pm1.EncryptPassword(testPassword)
	if err != nil {
		t.Fatalf("Failed to encrypt password with first instance: %v", err)
	}

	// Create second password manager instance (should use same key)
	pm2 := &PasswordManager{masterKeyPath: keyPath}
	
	decrypted, err := pm2.DecryptPassword(encrypted)
	if err != nil {
		t.Fatalf("Failed to decrypt password with second instance: %v", err)
	}

	if decrypted != testPassword {
		t.Fatalf("Decrypted password doesn't match original. Expected: %s, Got: %s", testPassword, decrypted)
	}
}

func TestPasswordManager_HasMasterKey(t *testing.T) {
	// Create a temporary directory for testing
	tempDir, err := os.MkdirTemp("", "ssh-manager-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	pm := &PasswordManager{
		masterKeyPath: filepath.Join(tempDir, "master.key"),
	}

	// Initially should not have master key
	if pm.HasMasterKey() {
		t.Fatal("Should not have master key initially")
	}

	// After encrypting a password, should have master key
	_, err = pm.EncryptPassword("test")
	if err != nil {
		t.Fatalf("Failed to encrypt password: %v", err)
	}

	if !pm.HasMasterKey() {
		t.Fatal("Should have master key after encryption")
	}
}

func TestPasswordManager_ResetMasterKey(t *testing.T) {
	// Create a temporary directory for testing
	tempDir, err := os.MkdirTemp("", "ssh-manager-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	pm := &PasswordManager{
		masterKeyPath: filepath.Join(tempDir, "master.key"),
	}

	// Create master key by encrypting a password
	testPassword := "test-password-789"
	encrypted, err := pm.EncryptPassword(testPassword)
	if err != nil {
		t.Fatalf("Failed to encrypt password: %v", err)
	}

	// Verify master key exists
	if !pm.HasMasterKey() {
		t.Fatal("Should have master key after encryption")
	}

	// Reset master key
	err = pm.ResetMasterKey()
	if err != nil {
		t.Fatalf("Failed to reset master key: %v", err)
	}

	// Verify master key is gone
	if pm.HasMasterKey() {
		t.Fatal("Should not have master key after reset")
	}

	// Verify old encrypted password can't be decrypted
	_, err = pm.DecryptPassword(encrypted)
	if err == nil {
		t.Fatal("Should not be able to decrypt with reset master key")
	}
}

func TestPasswordManager_InvalidEncryptedData(t *testing.T) {
	// Create a temporary directory for testing
	tempDir, err := os.MkdirTemp("", "ssh-manager-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	pm := &PasswordManager{
		masterKeyPath: filepath.Join(tempDir, "master.key"),
	}

	// Test invalid base64
	_, err = pm.DecryptPassword("invalid-base64!")
	if err == nil {
		t.Fatal("Should fail to decrypt invalid base64")
	}

	// Test too short encrypted data
	_, err = pm.DecryptPassword("dGVzdA==") // "test" in base64, too short
	if err == nil {
		t.Fatal("Should fail to decrypt too short data")
	}
}

func TestPromptPassword(t *testing.T) {
	// This test is mainly for coverage, as it's hard to test interactive input
	// In a real scenario, this would require mocking stdin
	t.Skip("Skipping interactive password prompt test")
}

func TestPromptConfirmPassword(t *testing.T) {
	// This test is mainly for coverage, as it's hard to test interactive input
	// In a real scenario, this would require mocking stdin
	t.Skip("Skipping interactive password confirmation test")
}