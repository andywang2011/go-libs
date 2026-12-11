package libs_test

import (
	"os"
	"testing"
)

// S-084: the crypto forwards are gone; callers import go-crypto directly.
func TestS084_CryptoForwardsRemoved(t *testing.T) {
	for _, path := range []string{"encrypt", "cryptox/pgp", "cryptox/aesx/gcm.go"} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("%s still exists", path)
		}
	}
}
