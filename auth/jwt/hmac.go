package jwt

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"fmt"
)

var (
	ErrInvalidKeySize = errors.New("invalid key size")
)

type HS256 struct {
	key []byte
}

func NewHS256(key []byte) (*HS256, error) {
	if len(key) < sha256.Size {
		return nil, ErrInvalidKeySize
	}

	return &HS256{key: bytes.Clone(key)}, nil
}

func (h *HS256) Algorithm() Algorithm {
	return AlgorithmHS256
}

func (h *HS256) Sign(message []byte) ([]byte, error) {
	if len(h.key) < sha256.Size {
		return nil, ErrInvalidKeySize
	}
	mac := hmac.New(sha256.New, h.key)
	_, err := mac.Write(message)
	if err != nil {
		return nil, fmt.Errorf("write hmac: %w", err)
	}

	return mac.Sum(nil), nil
}

func (h *HS256) Verify(message, signature []byte) error {
	expected, err := h.Sign(message)
	if err != nil {
		return fmt.Errorf("sign message: %w", err)
	}

	if ok := hmac.Equal(expected, signature); !ok {
		return ErrInvalidSignature
	}

	return nil
}
