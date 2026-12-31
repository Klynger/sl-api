// Package session creates the tokens that identify a logged-in browser. The
// browser gets the token, and the database only ever sees its hash.
package session

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
)

// NewToken returns a new random token: 32 random bytes, written as URL-safe
// base64 text without padding so it fits in a cookie.
func NewToken() string {
	raw := make([]byte, 32)
	// Read never returns an error: if the system cannot provide randomness, it
	// stops the program instead of handing out a guessable token.
	rand.Read(raw)

	return base64.RawURLEncoding.EncodeToString(raw)
}

// HashToken returns the SHA-256 hash of a token as hexadecimal text, which is
// what the sessions table stores and is searched by. A fast hash is enough here,
// unlike for passwords, because 32 random bytes cannot be guessed.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}
