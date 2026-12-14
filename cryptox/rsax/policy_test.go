package rsax

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"errors"
	"strings"
	"testing"
)

func testKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

// MD5, SHA-1 and SHA-224 are refused for signing and verifying alike.
func TestWeakSignatureHashesAreRefused(t *testing.T) {
	k := testKey(t)
	for _, h := range []crypto.Hash{crypto.MD5, crypto.SHA1, crypto.SHA224, crypto.Hash(0)} {
		if _, err := SignWithPKCS1v15([]byte("m"), k, h); !errors.Is(err, ErrWeakHash) {
			t.Errorf("sign pkcs1 %v: %v", h, err)
		}
		if _, err := SignWithPSS([]byte("m"), k, h); !errors.Is(err, ErrWeakHash) {
			t.Errorf("sign pss %v: %v", h, err)
		}
		if err := VerifySignWithPKCS1v15("m", "AA==", &k.PublicKey, h); !errors.Is(err, ErrWeakHash) {
			t.Errorf("verify pkcs1 %v: %v", h, err)
		}
		if err := VerifySignWithPSS("m", "AA==", &k.PublicKey, h); !errors.Is(err, ErrWeakHash) {
			t.Errorf("verify pss %v: %v", h, err)
		}
	}
	sig, err := SignWithPSS([]byte("m"), k, crypto.SHA256)
	if err != nil || VerifySignWithPSS("m", sig, &k.PublicKey, crypto.SHA256) != nil {
		t.Fatalf("SHA-256 round trip failed: %v", err)
	}
}

func TestOAEPInputBounds(t *testing.T) {
	k := testKey(t)
	if _, err := EncryptWithOAEP(make([]byte, MaxOAEPBytes+1), nil, &k.PublicKey, sha256.New()); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("oversized plaintext: %v", err)
	}
	if _, err := EncryptWithOAEP([]byte("x"), nil, &k.PublicKey, nil); err == nil {
		t.Fatal("nil hash accepted")
	}
	if _, err := DecryptWithOAEP(strings.Repeat("A", 4*MaxOAEPBytes), nil, k, sha256.New()); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("oversized ciphertext: %v", err)
	}
	// 3 bytes is not a whole RSA block: refused before any private-key operation.
	if _, err := DecryptWithOAEP("AAAA", nil, k, sha256.New()); err == nil {
		t.Fatal("ragged ciphertext accepted")
	}
	enc, err := EncryptWithOAEP([]byte("hello"), []byte("l"), &k.PublicKey, sha256.New())
	if err != nil {
		t.Fatal(err)
	}
	if got, err := DecryptWithOAEP(enc, []byte("l"), k, sha256.New()); err != nil || string(got) != "hello" {
		t.Fatalf("round trip: %q %v", got, err)
	}
}
