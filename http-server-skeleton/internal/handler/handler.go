package handler

import (
	"log"

	"http-server-skeleton/internal/store"
)

type Deps struct {
	Logger    *log.Logger
	UserStore store.UserStore
}

type Handler struct {
	logger    *log.Logger
	userStore store.UserStore
}

func New(d Deps) *Handler {
	return &Handler{
		logger:    d.Logger,
		userStore: d.UserStore,
	}
}
