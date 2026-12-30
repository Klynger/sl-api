// Package session creates the tokens that identify a logged-in browser. The
// browser gets the token, and the database only ever sees its hash.
package session

// NewToken returns a new random token: 32 random bytes, written as URL-safe
// base64 text without padding so it fits in a cookie.
func NewToken() string {
	// TODO(you): crypto/rand and encoding/base64
	panic("NewToken is not written yet")
}

// HashToken returns the SHA-256 hash of a token as hexadecimal text, which is
// what the sessions table stores and is searched by.
func HashToken(token string) string {
	// TODO(you): crypto/sha256 and encoding/hex
	panic("HashToken is not written yet")
}
