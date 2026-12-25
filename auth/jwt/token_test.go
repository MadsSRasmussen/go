package jwt_test

import (
	"bytes"
	"testing"

	"go.studsgaard.dev/auth/jwt"
)

func TestToken_Sign(t *testing.T) {
	sctx := setup(t)

	h, err := jwt.NewHS256(sctx.key)
	if err != nil {
		t.Fatalf("NewHS256() error = %v", err)
	}

	token := jwt.NewToken(jwt.RegisteredClaims{
		Subject:      sctx.token.Claims.Subject,
		IssuedAtTime: sctx.token.Claims.IssuedAtTime,
	})

	raw, err := token.Sign(h)
	if err != nil {
		t.Fatalf("Sign() error = %v", err)
	}
	if !bytes.Equal([]byte(raw), sctx.raw) {
		t.Fatalf("Sign() = %x, want %x", raw, sctx.raw)
	}
}
