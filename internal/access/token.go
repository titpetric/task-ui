package access

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
)

// TokenPrefix starts every token, marking one in a configuration file.
const TokenPrefix = "tui_"

// ErrTokenExpired reports a token past its expiry: it signs in nobody.
var ErrTokenExpired = errors.New("the token has expired")

// ErrMCPOnly reports an MCP token at a page or an API route: it signs in /api/mcp alone.
var ErrMCPOnly = errors.New("an MCP token signs in /api/mcp alone; a token of task-ui token reaches the rest")

// NewToken returns a new token for a client, 256 random bits, and its
// hash. The caller shows the token once and keeps only the hash.
func NewToken() (string, string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", "", err
	}
	token := TokenPrefix + hex.EncodeToString(buf)
	return token, HashToken(token), nil
}

// HashToken returns the sha256 hash storage keeps a token under: a token is random enough to need no bcrypt.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// BearerToken returns the token of an Authorization: Bearer header, or "".
func BearerToken(r *http.Request) string {
	scheme, token, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return strings.TrimSpace(token)
}
