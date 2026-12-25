package jwt

import "errors"

type Algorithm string

const (
	// HMAC using SHA256
	AlgorithmHS256 Algorithm = "HS256"
)

type Signer interface {
	Algorithm() Algorithm
	Sign(message []byte) ([]byte, error)
}

var ErrInvalidSignature = errors.New("invalid signature")

type Verifier interface {
	Algorithm() Algorithm
	Verify(message, signature []byte) error
}
