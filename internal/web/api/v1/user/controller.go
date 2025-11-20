package user

import (
	"encoding/json"
	"net/http"

	"go-exam/internal/domain/user"
)

type Controller struct {
	service user.Service
}

func NewController(service user.Service) *Controller {
	return &Controller{service}
}

func (c *Controller) CreateUser(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	json.NewDecoder(r.Body).Decode(&body)

	u, _ := c.service.CreateUser(body.Name)
	json.NewEncoder(w).Encode(u)
}

func (c *Controller) GetUser(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	u, _ := c.service.GetUser(id)
	json.NewEncoder(w).Encode(u)
}
