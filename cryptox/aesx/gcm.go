package aesx

import (
	"github.com/andywang2011/go-crypto/aesgcm"
)

// ErrCiphertextTooShort is returned when GCM input is shorter than nonce plus tag.
//
// Deprecated: use github.com/andywang2011/go-crypto/aesgcm.ErrCiphertextTooShort.
var ErrCiphertextTooShort = aesgcm.ErrCiphertextTooShort

// GCMEncrypt encrypts plaintext with AES-GCM using a random nonce.
//
// Deprecated: use github.com/andywang2011/go-crypto/aesgcm.Encrypt.
func GCMEncrypt(key, plaintext []byte) ([]byte, error) {
	return aesgcm.Encrypt(key, plaintext)
}

// GCMDecrypt decrypts data produced by GCMEncrypt and verifies the authentication tag.
//
// Deprecated: use github.com/andywang2011/go-crypto/aesgcm.Decrypt.
func GCMDecrypt(key, ciphertext []byte) ([]byte, error) {
	return aesgcm.Decrypt(key, ciphertext)
}

// GCMEncryptString encrypts plainText and returns base64(nonce || ciphertext || tag).
//
// Deprecated: use github.com/andywang2011/go-crypto/aesgcm.EncryptString.
func GCMEncryptString(key []byte, plainText string) (string, error) {
	return aesgcm.EncryptString(key, plainText)
}

// GCMDecryptString decrypts base64(nonce || ciphertext || tag) produced by GCMEncryptString.
//
// Deprecated: use github.com/andywang2011/go-crypto/aesgcm.DecryptString.
func GCMDecryptString(key []byte, cipherText string) (string, error) {
	return aesgcm.DecryptString(key, cipherText)
}
