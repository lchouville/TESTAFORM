package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
)

// NewAccessToken returns a participant access token (32 random bytes, hex)
// and the hash to store. The clear token only lives in the link given out.
func NewAccessToken() (token, hash string, err error) {
	buf := make([]byte, 32)
	if _, err = rand.Read(buf); err != nil {
		return "", "", err
	}
	token = hex.EncodeToString(buf)
	return token, HashAccessToken(token), nil
}

// HashAccessToken is the value stored in participant.access_token_hash.
func HashAccessToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
