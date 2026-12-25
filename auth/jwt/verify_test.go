package jwt_test

import (
	"bytes"
	"errors"
	"reflect"
	"testing"

	"go.studsgaard.dev/auth/jwt"
)

func TestVerify(t *testing.T) {
	sctx := setup(t)

	h, err := jwt.NewHS256(sctx.key)
	if err != nil {
		t.Fatalf("NewHS256() error = %v", err)
	}

	mtampered := bytes.Clone(sctx.raw)
	mtampered[bytes.IndexByte(mtampered, '.')+1] ^= 1

	stampered := bytes.Clone(sctx.raw)
	stampered[bytes.LastIndexByte(stampered, '.')+1] ^= 1

	tests := []struct {
		name  string
		token []byte
		want  error
	}{
		{
			name:  "verify valid token",
			token: sctx.raw,
			want:  nil,
		},
		{
			name:  "reject tampered message",
			token: mtampered,
			want:  jwt.ErrInvalidSignature,
		},
		{
			name:  "reject invalid signature",
			token: stampered,
			want:  jwt.ErrInvalidSignature,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := jwt.Verify[jwt.RegisteredClaims](string(tt.token), h)
			if !errors.Is(err, tt.want) {
				t.Fatalf("Verify() error = %v, want = %v", err, tt.want)
			}

			if tt.want != nil {
				if token != nil {
					t.Fatalf("Verify() returned token on failure")
				}
				return
			}

			if !reflect.DeepEqual(token, &sctx.token) {
				t.Fatalf("Verify() = %+v, want %+v", token, &sctx.token)
			}
		})
	}
}
