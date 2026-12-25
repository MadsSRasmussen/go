package jwt_test

import (
	"encoding/base64"
	"slices"
	"testing"

	"go.studsgaard.dev/auth/jwt"
)

type SetupContext struct {
	key       []byte
	message   []byte
	signature []byte
	raw       []byte

	token jwt.Token[jwt.RegisteredClaims]
}

func setup(t *testing.T) *SetupContext {
	ssignature := "YGxN-vhI6F8X9ng9XS5cVwozd56NGbP1UIfqz7d8zbg"
	signature, err := base64.RawURLEncoding.DecodeString(ssignature)
	if err != nil {
		t.Fatalf("decode signature string: %v", err)
	}
	message := []byte(
		"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwiaWF0IjoxMDAwMDAwfQ",
	)

	return &SetupContext{
		key:       []byte("fGNFCQopVMDLQwH0XS3dzw6IxxJL+r1XYr/YEHGi+TY="),
		message:   message,
		signature: signature,
		raw:       slices.Concat(message, []byte{'.'}, []byte(ssignature)),
		token: jwt.Token[jwt.RegisteredClaims]{
			Header: jwt.Header{
				Algorithm: "HS256",
				Type:      "JWT",
			},
			Claims: jwt.RegisteredClaims{
				Subject:      "1234567890",
				IssuedAtTime: new(jwt.UnixTimestamp(1_000_000)),
			},
		},
	}
}
