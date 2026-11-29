// Package pgp provides signed OpenPGP encryption and verified decryption helpers.
//
// Deprecated: use github.com/andywang2011/go-crypto/pgp.
package pgp

import (
	gpgp "github.com/andywang2011/go-crypto/pgp"
)

var (
	// ErrBlockTypeInvalid is returned when the armor block type does not match.
	ErrBlockTypeInvalid = gpgp.ErrBlockTypeInvalid
	// ErrEmptyKeyring is returned when a supplied key block contains no entities.
	ErrEmptyKeyring = gpgp.ErrEmptyKeyring
	// ErrNotSigned is returned when the decrypted message carries no signature.
	ErrNotSigned = gpgp.ErrNotSigned
	// ErrUnknownSigner is returned when the signing key is not in the supplied keyrings.
	ErrUnknownSigner = gpgp.ErrUnknownSigner
	// ErrPrivateKeyMissing is returned when no decryptable private key is available.
	ErrPrivateKeyMissing = gpgp.ErrPrivateKeyMissing
)

// EncryptBytes encrypts and signs; see go-crypto/pgp.
//
// Deprecated: use github.com/andywang2011/go-crypto/pgp.EncryptBytes.
func EncryptBytes(origBytes, recipientPublicKey, signerPrivateKey, signerPassphrase []byte, blockType string) ([]byte, error) {
	return gpgp.EncryptBytes(origBytes, recipientPublicKey, signerPrivateKey, signerPassphrase, blockType)
}

// DecryptBytes decrypts and verifies; see go-crypto/pgp.
//
// Deprecated: use github.com/andywang2011/go-crypto/pgp.DecryptBytes.
func DecryptBytes(encBytes, privateKey, passphrase, signerPublicKey []byte, blockType string) ([]byte, error) {
	return gpgp.DecryptBytes(encBytes, privateKey, passphrase, signerPublicKey, blockType)
}
