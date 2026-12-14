package web

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func WriteJSON(w http.ResponseWriter, data any, code int) error {
	body, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("marshal response data: %w", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)

	if _, err := w.Write(body); err != nil {
		return fmt.Errorf("write response body: %w", err)
	}
	return nil
}

type errorResponse struct {
	StatusCode int    `json:"-"`
	Message    string `json:"message"`
}

func (e *errorResponse) Error() string {
	return fmt.Sprintf("%d: %s", e.StatusCode, e.Message)
}

func WriteError(w http.ResponseWriter, message string, code int) error {
	res := errorResponse{
		Message: message,
	}

	return WriteJSON(w, &res, code)
}
