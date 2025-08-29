package jwtx

import (
	"crypto/ed25519"
	"encoding/base64"
)

func GenKeyPair() (string, string) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	pubKey := base64.StdEncoding.EncodeToString(pub)
	privKey := base64.StdEncoding.EncodeToString(priv)
	return pubKey, privKey
}
