package handler

import (
	"errors"
	"net/http"

	"http-server-skeleton/internal/httpjson"
	"http-server-skeleton/internal/model"
	"http-server-skeleton/internal/store"
	"http-server-skeleton/internal/validation"
)

type createUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req createUserRequest
	if err := httpjson.ReadJSON(w, r, &req); err != nil {
		httpjson.Error(w, r, err)
		return
	}

	v := validation.New()
	v.Required("name", req.Name)
	v.MinRunes("name", req.Name, 2)
	v.Required("email", req.Email)
	v.Email("email", req.Email)

	if !v.Valid() {
		httpjson.FailValidation(w, r, v.Errors)
		return
	}

	u := model.User{
		Name:  req.Name,
		Email: req.Email,
	}

	created, err := h.userStore.Create(ctx, u)
	if err != nil {
		// Example of mapping domain/storage errors to HTTP semantics
		if errors.Is(err, store.ErrDuplicateEmail) {
			httpjson.FailValidation(w, r, map[string]string{"email": "already exists"})
			return
		}
		httpjson.FailServer(w, r, err)
		return
	}

	_ = httpjson.WriteJSON(w, http.StatusCreated, httpjson.Envelope{
		"user": created,
	})
}
