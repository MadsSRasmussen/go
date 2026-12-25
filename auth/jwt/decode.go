package jwt

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
)

func decodeJSONSegment[T any](data []byte) (T, error) {
	var out T

	decoded, err := base64.RawURLEncoding.AppendDecode(nil, data)
	if err != nil {
		return out, fmt.Errorf("decode base64url: %w", err)
	}
	if !bytes.HasPrefix(bytes.TrimSpace(decoded), []byte{'{'}) {
		return out, errors.New("segment must be a JSON object")
	}

	err = json.Unmarshal(decoded, &out)
	return out, err
}

type parts struct {
	header    []byte
	claims    []byte
	signature []byte
	message   []byte
}

var ErrInvalidTokenFormat = errors.New("invalid token format")

func split(raw []byte) (parts, error) {
	dfirst := bytes.IndexByte(raw, '.')
	dlast := bytes.LastIndexByte(raw, '.')

	if dfirst <= 0 || dlast <= dfirst+1 || dlast == len(raw) {
		return parts{}, ErrInvalidTokenFormat
	}

	claims := raw[dfirst+1 : dlast]
	if bytes.IndexByte(claims, '.') != -1 {
		return parts{}, ErrInvalidTokenFormat
	}

	return parts{
		header:    raw[:dfirst],
		claims:    claims,
		signature: raw[dlast+1:],
		message:   raw[:dlast],
	}, nil
}
