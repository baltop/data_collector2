package services_test

import (
	"testing"

	"github.com/data-collector/backend/internal/config"
	"github.com/data-collector/backend/internal/services"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func init() {
	// Initialize config for tests
	config.Load()
}

func TestEncryptPassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
	}{
		{
			name:     "simple password",
			password: "password123",
		},
		{
			name:     "complex password",
			password: "P@ssw0rd!#$%^&*()",
		},
		{
			name:     "unicode password",
			password: "암호화테스트123",
		},
		{
			name:     "long password",
			password: "thisIsAVeryLongPasswordThatShouldStillWorkCorrectly1234567890",
		},
		{
			name:     "empty password",
			password: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encrypted, err := services.EncryptPassword(tt.password)
			require.NoError(t, err)

			if tt.password == "" {
				assert.Empty(t, encrypted)
				return
			}

			// Encrypted should be different from original
			assert.NotEqual(t, tt.password, encrypted)
			// Encrypted should not be empty
			assert.NotEmpty(t, encrypted)
		})
	}
}

func TestDecryptPassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
	}{
		{
			name:     "simple password",
			password: "password123",
		},
		{
			name:     "complex password",
			password: "P@ssw0rd!#$%^&*()",
		},
		{
			name:     "unicode password",
			password: "암호화테스트123",
		},
		{
			name:     "long password",
			password: "thisIsAVeryLongPasswordThatShouldStillWorkCorrectly1234567890",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Encrypt first
			encrypted, err := services.EncryptPassword(tt.password)
			require.NoError(t, err)

			// Then decrypt
			decrypted, err := services.DecryptPassword(encrypted)
			require.NoError(t, err)

			// Decrypted should match original
			assert.Equal(t, tt.password, decrypted)
		})
	}
}

func TestDecryptPassword_EmptyString(t *testing.T) {
	decrypted, err := services.DecryptPassword("")
	require.NoError(t, err)
	assert.Empty(t, decrypted)
}

func TestDecryptPassword_InvalidCiphertext(t *testing.T) {
	tests := []struct {
		name       string
		ciphertext string
	}{
		{
			name:       "invalid base64",
			ciphertext: "not-valid-base64!@#$",
		},
		{
			name:       "too short ciphertext",
			ciphertext: "YWJj", // "abc" in base64
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := services.DecryptPassword(tt.ciphertext)
			assert.Error(t, err)
		})
	}
}

func TestEncryptDecrypt_Consistency(t *testing.T) {
	password := "testPassword123!"

	// Encrypt multiple times
	encrypted1, err := services.EncryptPassword(password)
	require.NoError(t, err)

	encrypted2, err := services.EncryptPassword(password)
	require.NoError(t, err)

	// Due to random nonce, encrypted values should be different
	assert.NotEqual(t, encrypted1, encrypted2)

	// But both should decrypt to the same original
	decrypted1, err := services.DecryptPassword(encrypted1)
	require.NoError(t, err)
	assert.Equal(t, password, decrypted1)

	decrypted2, err := services.DecryptPassword(encrypted2)
	require.NoError(t, err)
	assert.Equal(t, password, decrypted2)
}
