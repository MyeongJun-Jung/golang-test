package user

import "github.com/go-chi/chi/v5"

func Routes(c *Controller) chi.Router {
	r := chi.NewRouter()
	r.Post("/", c.CreateUser)
	r.Get("/", c.GetUser)
	return r
}
