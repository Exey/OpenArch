package api

import "github.com/acme/sampleapp/store"

// Handler serves user requests.
type Handler struct {
	Repo store.Repo
}

func New(r store.Repo) *Handler { return &Handler{Repo: r} }
