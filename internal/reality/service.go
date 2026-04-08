package reality

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"

	"golang.org/x/crypto/curve25519"
)

type Keys struct {
	Private string
	Public  string
	ShortID string
}

func Generate() (*Keys, error) {
	var priv [32]byte
	rand.Read(priv[:])

	pub, _ := curve25519.X25519(priv[:], curve25519.Basepoint)

	short := make([]byte, 4)
	rand.Read(short)

	return &Keys{
		Private: base64.RawURLEncoding.EncodeToString(priv[:]),
		Public:  base64.RawURLEncoding.EncodeToString(pub),
		ShortID: hex.EncodeToString(short),
	}, nil
}
