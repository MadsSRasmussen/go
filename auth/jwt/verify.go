package jwt

import (
	"encoding/base64"
	"fmt"
)

// Verify verifies the signature of a compact JWT and decodes
// its claims into T.
func Verify[T any](raw string, verifier Verifier) (*Token[T], error) {
	parts, err := split([]byte(raw))
	if err != nil {
		return nil, err
	}

	header, err := decodeJSONSegment[Header](parts.header)
	if err != nil {
		return nil, fmt.Errorf("%w: decode header: %w", ErrInvalidTokenFormat, err)
	}
	if header.Algorithm != verifier.Algorithm() {
		return nil, ErrAlgorithmMismatch
	}

	signature, err := base64.RawURLEncoding.AppendDecode(nil, parts.signature)
	if err != nil {
		return nil, fmt.Errorf("%w: decode signature: %w", ErrInvalidTokenFormat, err)
	}

	if err := verifier.Verify(parts.message, signature); err != nil {
		return nil, fmt.Errorf("verify signature: %w", err)
	}

	claims, err := decodeJSONSegment[T](parts.claims)
	if err != nil {
		return nil, fmt.Errorf("%w: decode claims: %w", ErrInvalidTokenFormat, err)
	}

	return &Token[T]{
		Header: header,
		Claims: claims,
	}, nil
}
