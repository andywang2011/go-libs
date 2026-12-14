package rsax

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"strings"
	"testing"
)

func TestParse_PEMTypeMustMatchAndBase64WhitespaceIsIgnored(t *testing.T) {
	k, _ := rsa.GenerateKey(rand.Reader, 2048)
	der := x509.MarshalPKCS1PrivateKey(k)
	p1 := string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: der}))
	if _, err := ParsePKCS1PrivateKey(p1); err != nil {
		t.Fatal(err)
	}
	if _, err := ParsePKCS8PrivateKey(p1); err == nil || !strings.Contains(err.Error(), "want") {
		t.Fatalf("a PKCS#1 block must be rejected by the PKCS#8 parser clearly: %v", err)
	}
	b64 := strings.TrimSpace(strings.Split(strings.ReplaceAll(p1, "-----BEGIN RSA PRIVATE KEY-----", ""), "-----END")[0])
	if _, err := ParsePKCS1PrivateKey(b64); err != nil { // contains newlines
		t.Fatalf("wrapped base64: %v", err)
	}
}

func TestNilAndWeakKeysAndUnavailableHash(t *testing.T) {
	if _, err := SignWithPSS([]byte("m"), nil, crypto.SHA256); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("nil key: %v", err)
	}
	if err := VerifySignWithPSS("m", "AA==", nil, crypto.SHA256); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("nil pub: %v", err)
	}
	if _, err := DecryptWithOAEP("AA==", nil, nil, sha256.New()); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("nil dec key: %v", err)
	}
	strong, _ := rsa.GenerateKey(rand.Reader, 2048)
	if _, err := SignWithPKCS1v15([]byte("m"), strong, crypto.Hash(0)); !errors.Is(err, ErrHashUnavailable) {
		t.Fatalf("hash(0) must not panic: %v", err)
	}
	weak, err := rsa.GenerateKey(rand.Reader, 1024)
	if err != nil {
		t.Skip("cannot generate 1024-bit key")
	}
	if _, err := SignWithPSS([]byte("m"), weak, crypto.SHA256); !errors.Is(err, ErrWeakKey) {
		t.Fatalf("weak sign: %v", err)
	}
	if _, err := EncryptWithOAEP([]byte("m"), nil, &weak.PublicKey, sha256.New()); !errors.Is(err, ErrWeakKey) {
		t.Fatalf("weak encrypt: %v", err)
	}
}
