package httpjson

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Envelope is a convenience type for consistent JSON response bodies.
type Envelope map[string]any

var (
	ErrBadJSON            = errors.New("bad json")
	ErrBodyTooLarge       = errors.New("request body too large")
	ErrUnknownField       = errors.New("unknown field")
	ErrEmptyBody          = errors.New("empty request body")
	ErrMultipleJSONValues = errors.New("body must contain a single json value")
	ErrUnsupportedMedia   = errors.New("unsupported media type")
	ErrInvalidContentType = errors.New("invalid content type")
)

// ReadJSON reads JSON from the request body into dst with some "production-ish" safety:
// - 1MB max body
// - rejects unknown fields
// - requires exactly one JSON object/value
func ReadJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	if r.Body == nil {
		return ErrEmptyBody
	}
	defer r.Body.Close()

	// Enforce JSON content-type (allow charset)
	ct := r.Header.Get("Content-Type")
	if ct != "" {
		parts := strings.Split(ct, ";")
		mediaType := strings.TrimSpace(parts[0])
		if mediaType != "application/json" {
			return ErrUnsupportedMedia
		}
	} else {
		// Many clients omit Content-Type; decide policy. We'll allow it.
	}

	const maxBody = 1 << 20 // 1 MiB
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		var (
			syntaxErr        *json.SyntaxError
			unmarshalTypeErr *json.UnmarshalTypeError
			invalidUnmarshal *json.InvalidUnmarshalError
		)

		switch {
		case errors.As(err, &syntaxErr):
			return fmt.Errorf("%w: syntax error at byte %d", ErrBadJSON, syntaxErr.Offset)
		case errors.Is(err, io.ErrUnexpectedEOF):
			return fmt.Errorf("%w: malformed json", ErrBadJSON)
		case errors.As(err, &unmarshalTypeErr):
			return fmt.Errorf("%w: wrong type for field %q (at byte %d)", ErrBadJSON, unmarshalTypeErr.Field, unmarshalTypeErr.Offset)
		case strings.HasPrefix(err.Error(), "json: unknown field "):
			return fmt.Errorf("%w: %s", ErrUnknownField, strings.TrimPrefix(err.Error(), "json: "))
		case errors.Is(err, io.EOF):
			return ErrEmptyBody
		case errors.As(err, &invalidUnmarshal):
			// programmer error
			return err
		case errors.Is(err, http.ErrBodyReadAfterClose):
			return err
		default:
			// includes MaxBytesReader errors, which present as *http.maxBytesError
			if strings.Contains(err.Error(), "http: request body too large") {
				return ErrBodyTooLarge
			}
			return err
		}
	}

	// Ensure only a single JSON value.
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		if err == nil {
			return ErrMultipleJSONValues
		}
		return fmt.Errorf("%w: %v", ErrBadJSON, err)
	}

	return nil
}

func WriteJSON(w http.ResponseWriter, status int, body Envelope) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(true)
	enc.SetIndent("", "  ")

	if err := enc.Encode(body); err != nil {
		return err
	}

	_, err := w.Write(buf.Bytes())
	return err
}
