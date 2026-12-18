package httpx

import "github.com/go-chi/chi/v5"

func NewRouter(h *Handler) *chi.Mux {
	r := chi.NewRouter()

	r.Get("/notes/offset", h.ListOffset)
	r.Get("/notes/keyset", h.ListKeyset)
	r.Get("/notes/n1", h.GetManyNPlusOne)
	r.Get("/notes/batch", h.GetManyBatch)
	r.Get("/notes/search", h.Search)
	r.Post("/notes", h.CreateNote)

	return r
}
