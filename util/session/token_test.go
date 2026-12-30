package session_test

import (
	"encoding/base64"
	"testing"

	sessionUtil "sl-api/util/session"
	testUtil "sl-api/util/test"
)

func TestNewToken_Is32BytesOfCookieSafeText(t *testing.T) {
	t.Parallel()

	raw, err := base64.RawURLEncoding.DecodeString(sessionUtil.NewToken())
	testUtil.NoError(t, err)
	testUtil.Equal(t, len(raw), 32)
}

func TestNewToken_IsDifferentEveryTime(t *testing.T) {
	t.Parallel()

	seen := map[string]bool{}
	for range 1000 {
		token := sessionUtil.NewToken()
		testUtil.Equal(t, seen[token], false)
		seen[token] = true
	}
}

// The expected value is the published SHA-256 test vector for "abc".
func TestHashToken_IsSHA256InHex(t *testing.T) {
	t.Parallel()

	testUtil.Equal(t,
		sessionUtil.HashToken("abc"),
		"ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad",
	)
}
