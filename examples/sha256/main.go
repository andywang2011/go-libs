// SHA-256 / HMAC / random token demo.
package main

import (
	"fmt"

	"github.com/andywang2011/go-libs/hash"
	"github.com/andywang2011/go-libs/random"
)

func main() {
	fmt.Println("sha256:", hash.SHA256Hex("payload"))
	fmt.Println("hmac:", hash.HMACSHA256Hex([]byte("key"), []byte("payload")))
	fmt.Println("request id:", random.MustToken(16))
}
