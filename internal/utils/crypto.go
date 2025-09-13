package utils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"golang.org/x/crypto/pbkdf2"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"golang.org/x/term"
)

const (
	// Encryption parameters
	saltSize   = 32
	nonceSize  = 12
	keySize    = 32
	iterations = 100000
)

// PasswordManager handles secure password storage and retrieval
type PasswordManager struct {
	masterKeyPath string
}

// NewPasswordManager creates a new password manager
func NewPasswordManager() (*PasswordManager, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get user home directory: %w", err)
	}

	keyPath := filepath.Join(homeDir, ".ssh-manager", "master.key")
	return &PasswordManager{
		masterKeyPath: keyPath,
	}, nil
}

// EncryptPassword encrypts a password using AES-256-GCM with a master key
func (pm *PasswordManager) EncryptPassword(password string) (string, error) {
	if password == "" {
		return "", nil
	}

	masterKey, err := pm.getMasterKey()
	if err != nil {
		return "", fmt.Errorf("failed to get master key: %w", err)
	}

	// Generate a random salt
	salt := make([]byte, saltSize)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return "", fmt.Errorf("failed to generate salt: %w", err)
	}

	// Derive encryption key from master key and salt
	key := pbkdf2.Key(masterKey, salt, iterations, keySize, sha256.New)

	// Create AES cipher
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %w", err)
	}

	// Create GCM mode
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create GCM: %w", err)
	}

	// Generate nonce
	nonce := make([]byte, nonceSize)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("failed to generate nonce: %w", err)
	}

	// Encrypt the password
	ciphertext := gcm.Seal(nil, nonce, []byte(password), nil)

	// Combine salt + nonce + ciphertext and encode as base64
	encrypted := append(salt, nonce...)
	encrypted = append(encrypted, ciphertext...)

	return base64.StdEncoding.EncodeToString(encrypted), nil
}

// DecryptPassword decrypts a password using the master key
func (pm *PasswordManager) DecryptPassword(encryptedPassword string) (string, error) {
	if encryptedPassword == "" {
		return "", nil
	}

	// Decode from base64
	encrypted, err := base64.StdEncoding.DecodeString(encryptedPassword)
	if err != nil {
		return "", fmt.Errorf("failed to decode encrypted password: %w", err)
	}

	if len(encrypted) < saltSize+nonceSize {
		return "", errors.New("invalid encrypted password format")
	}

	// Extract salt, nonce, and ciphertext
	salt := encrypted[:saltSize]
	nonce := encrypted[saltSize : saltSize+nonceSize]
	ciphertext := encrypted[saltSize+nonceSize:]

	masterKey, err := pm.getMasterKey()
	if err != nil {
		return "", fmt.Errorf("failed to get master key: %w", err)
	}

	// Derive decryption key
	key := pbkdf2.Key(masterKey, salt, iterations, keySize, sha256.New)

	// Create AES cipher
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %w", err)
	}

	// Create GCM mode
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create GCM: %w", err)
	}

	// Decrypt the password
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("failed to decrypt password: %w", err)
	}

	return string(plaintext), nil
}

// getMasterKey retrieves or creates the master key
func (pm *PasswordManager) getMasterKey() ([]byte, error) {
	// Check if master key file exists
	if _, err := os.Stat(pm.masterKeyPath); os.IsNotExist(err) {
		return pm.createMasterKey()
	}

	// Read existing master key
	keyData, err := os.ReadFile(pm.masterKeyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read master key: %w", err)
	}

	// Decode from base64
	masterKey, err := base64.StdEncoding.DecodeString(string(keyData))
	if err != nil {
		return nil, fmt.Errorf("failed to decode master key: %w", err)
	}

	return masterKey, nil
}

// createMasterKey creates a new master key
func (pm *PasswordManager) createMasterKey() ([]byte, error) {
	// Create config directory if it doesn't exist
	configDir := filepath.Dir(pm.masterKeyPath)
	if err := os.MkdirAll(configDir, 0700); err != nil {
		return nil, fmt.Errorf("failed to create config directory: %w", err)
	}

	// Generate random master key
	masterKey := make([]byte, keySize)
	if _, err := io.ReadFull(rand.Reader, masterKey); err != nil {
		return nil, fmt.Errorf("failed to generate master key: %w", err)
	}

	// Encode to base64 and save
	keyData := base64.StdEncoding.EncodeToString(masterKey)
	if err := os.WriteFile(pm.masterKeyPath, []byte(keyData), 0600); err != nil {
		return nil, fmt.Errorf("failed to save master key: %w", err)
	}

	return masterKey, nil
}

// PromptPassword prompts the user for a password securely
func PromptPassword(prompt string) (string, error) {
	fmt.Print(prompt)
	
	// Read password without echoing
	password, err := term.ReadPassword(int(syscall.Stdin))
	if err != nil {
		return "", fmt.Errorf("failed to read password: %w", err)
	}
	
	fmt.Println() // Add newline after password input
	return string(password), nil
}

// PromptConfirmPassword prompts for password confirmation
func PromptConfirmPassword(prompt string) (string, error) {
	password, err := PromptPassword(prompt)
	if err != nil {
		return "", err
	}

	confirm, err := PromptPassword("Confirm password: ")
	if err != nil {
		return "", err
	}

	if password != confirm {
		return "", errors.New("passwords do not match")
	}

	return password, nil
}

// HasMasterKey checks if a master key exists
func (pm *PasswordManager) HasMasterKey() bool {
	_, err := os.Stat(pm.masterKeyPath)
	return err == nil
}

// ResetMasterKey removes the existing master key (use with caution)
func (pm *PasswordManager) ResetMasterKey() error {
	if err := os.Remove(pm.masterKeyPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove master key: %w", err)
	}
	return nil
}