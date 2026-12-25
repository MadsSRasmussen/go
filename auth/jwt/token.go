package jwt

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
)

type Header struct {
	Algorithm   Algorithm `json:"alg"`
	Type        string    `json:"typ,omitempty"`
	KeyID       string    `json:"kid,omitempty"`
	ContentType string    `json:"cty,omitempty"`
}

type Token[T any] struct {
	Header Header
	Claims T
}

func NewToken[T any](claims T) *Token[T] {
	return &Token[T]{
		Header: Header{
			Type: "JWT",
		},
		Claims: claims,
	}
}

func (t *Token[T]) SigningMessage() ([]byte, error) {
	hser, err := json.Marshal(t.Header)
	if err != nil {
		return nil, fmt.Errorf("marshal header: %w", err)
	}
	cser, err := json.Marshal(t.Claims)
	if err != nil {
		return nil, fmt.Errorf("marshal claims: %w", err)
	}
	if cser[0] != '{' {
		return nil, errors.New("claims must serialize to a JSON object")
	}

	encoder := base64.RawURLEncoding

	var out []byte
	out = encoder.AppendEncode(out, hser)
	out = append(out, '.')
	out = encoder.AppendEncode(out, cser)

	return out, nil
}

var ErrAlgorithmMismatch = errors.New("algorithm mismatch")

func (t *Token[T]) Sign(signer Signer) (string, error) {
	if t.Header.Algorithm != "" && t.Header.Algorithm != signer.Algorithm() {
		return "", ErrAlgorithmMismatch
	}
	t.Header.Algorithm = signer.Algorithm()

	message, err := t.SigningMessage()
	if err != nil {
		return "", err
	}

	signature, err := signer.Sign(message)
	if err != nil {
		return "", fmt.Errorf("sign message: %w", err)
	}

	out := append(message, '.')
	out = base64.RawURLEncoding.AppendEncode(out, signature)

	return string(out), nil
}
