package jwt

import (
	"time"
)

// Audience is technically either string or string array.
// Currently, only string array is supported.
type Audience []string

type UnixTimestamp int64

func NewUnixTimestamp(t time.Time) *UnixTimestamp {
	return new(UnixTimestamp(t.Unix()))
}

func (t UnixTimestamp) Time() time.Time {
	return time.Unix(int64(t), 0).UTC()
}

type RegisteredClaims struct {
	Issuer         string         `json:"iss,omitempty"`
	Subject        string         `json:"sub,omitempty"`
	Audience       Audience       `json:"aud,omitempty"`
	ExpirationTime *UnixTimestamp `json:"exp,omitempty"`
	NotBeforeTime  *UnixTimestamp `json:"nbf,omitempty"`
	IssuedAtTime   *UnixTimestamp `json:"iat,omitempty"`
	ID             string         `json:"jti,omitempty"`
}
