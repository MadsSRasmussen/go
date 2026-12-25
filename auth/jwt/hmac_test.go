package jwt_test

import (
	"bytes"
	"errors"
	"testing"

	"go.studsgaard.dev/auth/jwt"
)

func TestHS256_InvalidKey(t *testing.T) {
	_, err := jwt.NewHS256(nil)
	if !errors.Is(err, jwt.ErrInvalidKeySize) {
		t.Errorf("NewHs256(nil) error = %v, want %v", err, jwt.ErrInvalidKeySize)
	}
}

func TestHS256_Sign(t *testing.T) {
	sctx := setup(t)

	h, err := jwt.NewHS256(sctx.key)
	if err != nil {
		t.Fatalf("NewHS256() error = %v", err)
	}
	got, err := h.Sign(sctx.message)
	if err != nil {
		t.Fatalf("Sign() error = %v", err)
	}
	if !bytes.Equal(got, sctx.signature) {
		t.Fatalf("Sign() = %x, want %x", got, sctx.signature)
	}
}

func TestHS256_Verify(t *testing.T) {
	sctx := setup(t)

	stampered := bytes.Clone(sctx.signature)
	stampered[0] ^= 1

	mtampered := bytes.Clone(sctx.message)
	mtampered[0] ^= 1

	h, err := jwt.NewHS256(sctx.key)
	if err != nil {
		t.Fatalf("NewHS256() error = %v", err)
	}

	tests := []struct {
		name      string
		message   []byte
		signature []byte
		wantErr   error
	}{
		{"ok", sctx.message, sctx.signature, nil},
		{"tampered signature", sctx.message, stampered, jwt.ErrInvalidSignature},
		{"truncated signature", sctx.message, sctx.signature[:31], jwt.ErrInvalidSignature},
		{"tampered message", mtampered, sctx.signature, jwt.ErrInvalidSignature},
		{"truncated message", sctx.message[:7], sctx.signature, jwt.ErrInvalidSignature},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := h.Verify(tt.message, tt.signature)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Verify() error = %v, want = %v", err, tt.wantErr)
			}
		})
	}
}
