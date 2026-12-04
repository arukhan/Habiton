// Run: go run scripts/gen_vapid.go
// Keep the PRIVATE key secret. Never commit it or paste it into chat.
package main

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"log"
)

func main() {
	private, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("VAPID_PUBLIC_KEY=" + base64.RawURLEncoding.EncodeToString(private.PublicKey().Bytes()))
	fmt.Println("VAPID_PRIVATE_KEY=" + base64.RawURLEncoding.EncodeToString(private.Bytes()))
	fmt.Println("Store these values ONLY in Render Backend environment variables.")
}
