package work

import (
	"encoding/json"
	"net/http"

	workapp "go-exam/internal/app/work"
	workquery "go-exam/internal/query/work"
)

type Controller struct {
	App   *workapp.WorkUsecase
	Query *workquery.WorkWithUserQuery
}

func NewController(app *workapp.WorkUsecase, q *workquery.WorkWithUserQuery) *Controller {
	return &Controller{app, q}
}

func (c *Controller) Create(w http.ResponseWriter, r *http.Request) {
	var body struct {
		UserID string `json:"user_id"`
		Title  string `json:"title"`
	}
	json.NewDecoder(r.Body).Decode(&body)

	result, err := c.App.CreateWorkWithPolicy(body.UserID, body.Title)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	json.NewEncoder(w).Encode(result)
}

func (c *Controller) Detail(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")

	dto, err := c.Query.Find(id)
	if err != nil {
		http.Error(w, "not found", 404)
		return
	}

	json.NewEncoder(w).Encode(dto)
}
