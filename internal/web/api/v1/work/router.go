package work

import "github.com/go-chi/chi/v5"

func Routes(c *Controller) chi.Router {
	r := chi.NewRouter()
	r.Post("/", c.Create)
	r.Get("/", c.Detail)
	return r
}
