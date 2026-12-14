package rsax

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
)

func digest(data []byte, h crypto.Hash) ([]byte, error) {
	if !h.Available() {
		return nil, ErrHashUnavailable
	}
	w := h.New()
	w.Write(data) // hash.Hash.Write never returns an error
	return w.Sum(nil), nil
}

// SignWithPKCS1v15 signs data with RSASSA-PKCS1-v1_5 and returns the signature as standard base64.
func SignWithPKCS1v15(data []byte, prikey *rsa.PrivateKey, hash crypto.Hash) (string, error) {
	if err := checkPrivate(prikey, true); err != nil {
		return "", err
	}
	hashed, err := digest(data, hash)
	if err != nil {
		return "", err
	}
	sig, err := rsa.SignPKCS1v15(rand.Reader, prikey, hash, hashed)
	if err != nil {
		return "", err
	}

	s := base64.StdEncoding.EncodeToString(sig)
	return s, nil
}

// VerifySignWithPKCS1v15 verifies a base64 RSASSA-PKCS1-v1_5 signature over data.
func VerifySignWithPKCS1v15(data, sign string, pubkey *rsa.PublicKey, hash crypto.Hash) error {
	sig, err := base64.StdEncoding.DecodeString(sign)
	if err != nil {
		return err
	}

	if err := checkPublic(pubkey, false); err != nil {
		return err
	}
	hashed, err := digest([]byte(data), hash)
	if err != nil {
		return err
	}
	return rsa.VerifyPKCS1v15(pubkey, hash, hashed, sig)
}

// SignWithPSS signs data with RSASSA-PSS and returns the signature as standard base64.
func SignWithPSS(data []byte, prikey *rsa.PrivateKey, hash crypto.Hash) (string, error) {
	if err := checkPrivate(prikey, true); err != nil {
		return "", err
	}
	hashed, err := digest(data, hash)
	if err != nil {
		return "", err
	}
	sign, err := rsa.SignPSS(rand.Reader, prikey, hash, hashed, nil)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(sign), nil
}

// VerifySignWithPSS verifies a base64 RSASSA-PSS signature over data.
func VerifySignWithPSS(data, sign string, pubkey *rsa.PublicKey, hash crypto.Hash) error {
	sig, err := base64.StdEncoding.DecodeString(sign)
	if err != nil {
		return err
	}

	if err := checkPublic(pubkey, false); err != nil {
		return err
	}
	hashed, err := digest([]byte(data), hash)
	if err != nil {
		return err
	}
	return rsa.VerifyPSS(pubkey, hash, hashed, sig, nil)
}
