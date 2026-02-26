package httpjson

import (
	"errors"
	"net/http"
)

type errorResponse struct {
	Error apiError `json:"error"`
}

type apiError struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

func Error(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrEmptyBody):
		Fail(w, r, http.StatusBadRequest, "bad_request", "empty request body", nil)
	case errors.Is(err, ErrBodyTooLarge):
		Fail(w, r, http.StatusRequestEntityTooLarge, "request_too_large", "request body too large", map[string]any{"max_bytes": 1 << 20})
	case errors.Is(err, ErrMultipleJSONValues):
		Fail(w, r, http.StatusBadRequest, "bad_request", "body must contain a single JSON value", nil)
	case errors.Is(err, ErrUnknownField):
		Fail(w, r, http.StatusBadRequest, "bad_request", "unknown field in JSON body", map[string]any{"hint": err.Error()})
	case errors.Is(err, ErrBadJSON):
		Fail(w, r, http.StatusBadRequest, "bad_request", "invalid JSON", map[string]any{"hint": err.Error()})
	case errors.Is(err, ErrUnsupportedMedia):
		Fail(w, r, http.StatusUnsupportedMediaType, "unsupported_media_type", "Content-Type must be application/json", nil)
	default:
		FailServer(w, r, err)
	}
}

func FailValidation(w http.ResponseWriter, r *http.Request, fieldErrors map[string]string) {
	details := make(map[string]any, len(fieldErrors))
	for k, v := range fieldErrors {
		details[k] = v
	}
	Fail(w, r, http.StatusUnprocessableEntity, "validation_failed", "validation failed", details)
}

func FailServer(w http.ResponseWriter, r *http.Request, err error) {
	Fail(w, r, http.StatusInternalServerError, "internal", "internal server error", nil)
}

func Fail(w http.ResponseWriter, r *http.Request, status int, code, message string, details map[string]any) {
	_ = WriteJSON(w, status, Envelope{
		"error": apiError{
			Code:    code,
			Message: message,
			Details: details,
		},
	})
}
