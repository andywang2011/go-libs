package rsax

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"errors"
	"hash"
)

// EncryptWithOAEP encrypts src with RSA-OAEP in chunks and returns the concatenated ciphertext as standard base64.
func EncryptWithOAEP(src, label []byte, key *rsa.PublicKey, h hash.Hash) (string, error) {
	if err := checkPublic(key, true); err != nil {
		return "", err
	}
	if h == nil {
		return "", errors.New("rsax: nil hash")
	}
	if len(src) > MaxOAEPBytes {
		return "", ErrTooLarge
	}
	chunk := key.Size() - 2*h.Size() - 2
	if chunk <= 0 {
		return "", errors.New("hash size is too long for this key size")
	}
	end := len(src)
	buf := bytes.NewBuffer(nil)
	l := 0
	for l < end {
		r := l + chunk
		if r > end {
			r = end
		}
		b, err := rsa.EncryptOAEP(h, rand.Reader, key, src[l:r], label)
		if err != nil {
			return "", err
		}
		buf.Write(b)
		l = r
	}
	return base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

// DecryptWithOAEP decrypts the base64 output of EncryptWithOAEP.
func DecryptWithOAEP(s string, label []byte, key *rsa.PrivateKey, h hash.Hash) ([]byte, error) {
	if err := checkPrivate(key, false); err != nil {
		return nil, err
	}
	if h == nil {
		return nil, errors.New("rsax: nil hash")
	}
	if base64.StdEncoding.DecodedLen(len(s)) > MaxOAEPBytes*2 {
		return nil, ErrTooLarge
	}
	src, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, err
	}
	chunk := key.Size()
	if len(src)%chunk != 0 {
		return nil, errors.New("rsax: ciphertext length is not a multiple of the key size") // fail before any private-key operation
	}
	end := len(src)
	buf := bytes.NewBuffer(nil)
	l := 0
	for l < end {
		r := l + chunk
		if r > end {
			r = end
		}
		b, err := rsa.DecryptOAEP(h, rand.Reader, key, src[l:r], label)
		if err != nil {
			return nil, err
		}
		buf.Write(b)
		l = r
	}
	return buf.Bytes(), nil
}
