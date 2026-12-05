package shortcode

import (
	"crypto/rand"
	"math/big"
	"regexp"
)

const alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

var pattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{3,32}$`)

// Words that would clash with our own routes.
var reserved = map[string]bool{
	"api":    true,
	"health": true,
	"admin":  true,
}

// Generate returns a random base62 code of length n using a secure random source.
func Generate(n int) (string, error) {
	max := big.NewInt(int64(len(alphabet)))
	buf := make([]byte, n)
	for i := range buf {
		v, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		buf[i] = alphabet[v.Int64()]
	}
	return string(buf), nil
}

// Valid reports whether s has the shape of a code or alias.
func Valid(s string) bool {
	return pattern.MatchString(s)
}

// ValidAlias is Valid plus a check that the alias isn't a reserved word.
func ValidAlias(s string) bool {
	return Valid(s) && !reserved[s]
}
