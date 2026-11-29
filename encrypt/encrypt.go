// Package encrypt provides a DI-friendly AES-256-GCM string encryption service.
//
// Deprecated: use github.com/andywang2011/go-crypto/encrypt.
package encrypt

import (
	gocryptencrypt "github.com/andywang2011/go-crypto/encrypt"
)

// KeySize is the required key length in bytes (AES-256).
const KeySize = gocryptencrypt.KeySize

// ErrInvalidKeySize is returned when EncryptConfig.Key is not exactly KeySize bytes.
var ErrInvalidKeySize = gocryptencrypt.ErrInvalidKeySize

// EncryptConfig holds AES-256-GCM encryption settings.
//
// Deprecated: use github.com/andywang2011/go-crypto/encrypt.Config.
type EncryptConfig = gocryptencrypt.Config

// EncryptService performs AES-256-GCM encrypt/decrypt with an injected key.
// Ciphertext strings are base64(nonce || ciphertext || tag).
//
// Deprecated: use github.com/andywang2011/go-crypto/encrypt.Service.
type EncryptService = gocryptencrypt.Service

// NewEncryptService copies the key from an existing service.
//
// Deprecated: use github.com/andywang2011/go-crypto/encrypt.New.
func NewEncryptService(e *EncryptService) *EncryptService {
	return gocryptencrypt.New(e)
}

// NewEncryptServiceFromConfig constructs a service from config (Wire / tests).
//
// Deprecated: use github.com/andywang2011/go-crypto/encrypt.NewFromConfig.
func NewEncryptServiceFromConfig(cfg EncryptConfig) (*EncryptService, error) {
	return gocryptencrypt.NewFromConfig(cfg)
}
