package rsax

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"
)

// MinKeyBits is the smallest RSA modulus the signing and encrypting functions
// accept (NIST SP 800-131A). Verification and decryption still work with
// shorter keys so data from older partners can be read.
const MinKeyBits = 2048

// MaxOAEPBytes bounds the plaintext or ciphertext of one OAEP call. Every chunk
// costs an RSA private-key operation, so unbounded input is a CPU-exhaustion
// vector when the data comes from outside.
const MaxOAEPBytes = 1 << 20

var (
	// ErrInvalidKey is returned for a nil key.
	ErrInvalidKey = errors.New("rsax: invalid key")
	// ErrWeakKey is returned when a key to sign or encrypt with is shorter than MinKeyBits.
	ErrWeakKey = errors.New("rsax: RSA key too short")
	// ErrWeakHash is returned when a signature hash is weaker than SHA-256 (MD5, SHA-1, SHA-224, or none).
	ErrWeakHash = errors.New("rsax: hash weaker than SHA-256")
	// ErrTooLarge is returned when the data to encrypt or decrypt exceeds MaxOAEPBytes.
	ErrTooLarge = errors.New("rsax: input too large")
	// ErrHashUnavailable is returned when the crypto.Hash is not linked into the binary.
	ErrHashUnavailable = errors.New("rsax: hash function unavailable")
)

// decodeKey returns the DER bytes of key, given as PEM with the exact block
// type or as standard base64 DER. Whitespace in the base64 form (line breaks
// from a pasted key) is ignored.
func decodeKey(key, pemType string) ([]byte, error) {
	if strings.Contains(key, "-----BEGIN") {
		block, _ := pem.Decode([]byte(key))
		if block == nil {
			return nil, fmt.Errorf("rsax: invalid PEM for %s", pemType)
		}
		if block.Type != pemType {
			return nil, fmt.Errorf("rsax: PEM block is %q, want %q", block.Type, pemType)
		}
		return block.Bytes, nil
	}
	clean := strings.Map(func(r rune) rune {
		if r == ' ' || r == '\n' || r == '\r' || r == '\t' {
			return -1
		}
		return r
	}, key)
	der, err := base64.StdEncoding.DecodeString(clean)
	if err != nil {
		return nil, fmt.Errorf("rsax: key is neither PEM nor base64: %w", err)
	}
	return der, nil
}

// ParsePKCS1PrivateKey parses an RSA private key in PKCS#1 form, given as PEM ("RSA PRIVATE KEY") or standard base64 DER.
func ParsePKCS1PrivateKey(key string) (*rsa.PrivateKey, error) {
	der, err := decodeKey(key, "RSA PRIVATE KEY")
	if err != nil {
		return nil, err
	}
	return x509.ParsePKCS1PrivateKey(der)
}

// ParsePKCS1PublicKey parses an RSA public key in PKCS#1 form, given as PEM ("RSA PUBLIC KEY") or standard base64 DER.
func ParsePKCS1PublicKey(key string) (*rsa.PublicKey, error) {
	der, err := decodeKey(key, "RSA PUBLIC KEY")
	if err != nil {
		return nil, err
	}
	return x509.ParsePKCS1PublicKey(der)
}

// ParsePKCS8PrivateKey parses an RSA private key in PKCS#8 form, given as PEM ("PRIVATE KEY") or standard base64 DER. Non-RSA keys are rejected.
func ParsePKCS8PrivateKey(key string) (*rsa.PrivateKey, error) {
	der, err := decodeKey(key, "PRIVATE KEY")
	if err != nil {
		return nil, err
	}
	parsed, err := x509.ParsePKCS8PrivateKey(der)
	if err != nil {
		return nil, err
	}
	rsaKey, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("rsax: not an RSA private key: %T", parsed)
	}
	return rsaKey, nil
}

// ParsePKCS8PublicKey parses an RSA public key in PKIX form, given as PEM ("PUBLIC KEY") or standard base64 DER. Non-RSA keys are rejected.
func ParsePKCS8PublicKey(key string) (*rsa.PublicKey, error) {
	der, err := decodeKey(key, "PUBLIC KEY")
	if err != nil {
		return nil, err
	}
	parsed, err := x509.ParsePKIXPublicKey(der)
	if err != nil {
		return nil, err
	}
	pub, ok := parsed.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("rsax: not an RSA public key: %T", parsed)
	}
	return pub, nil
}

func checkPrivate(k *rsa.PrivateKey, forUse bool) error {
	if k == nil || k.N == nil {
		return ErrInvalidKey
	}
	if forUse && k.N.BitLen() < MinKeyBits {
		return ErrWeakKey
	}
	return nil
}

func checkPublic(k *rsa.PublicKey, forUse bool) error {
	if k == nil || k.N == nil {
		return ErrInvalidKey
	}
	if forUse && k.N.BitLen() < MinKeyBits {
		return ErrWeakKey
	}
	return nil
}
