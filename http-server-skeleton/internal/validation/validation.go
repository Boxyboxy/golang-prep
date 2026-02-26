package validation

import (
	"net/mail"
	"strings"
	"unicode/utf8"
)

type Validator struct {
	Errors map[string]string
}

func New() *Validator {
	return &Validator{Errors: make(map[string]string)}
}

func (v *Validator) Valid() bool {
	return len(v.Errors) == 0
}

func (v *Validator) Required(field, value string) {
	if strings.TrimSpace(value) == "" {
		v.add(field, "is required")
	}
}

func (v *Validator) MinRunes(field, value string, min int) {
	if strings.TrimSpace(value) == "" {
		return
	}
	if utf8.RuneCountInString(value) < min {
		v.add(field, "is too short")
	}
}

func (v *Validator) Email(field, value string) {
	if strings.TrimSpace(value) == "" {
		return
	}
	_, err := mail.ParseAddress(value)
	if err != nil {
		v.add(field, "must be a valid email address")
	}
}

func (v *Validator) add(field, msg string) {
	// first error wins
	if _, exists := v.Errors[field]; exists {
		return
	}
	v.Errors[field] = msg
}
