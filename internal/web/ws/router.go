package ws

import "github.com/go-chi/chi/v5"

func Routes(hub *Hub) chi.Router {
	r := chi.NewRouter()
	r.Get("/", Handler(hub))
	return r
}
