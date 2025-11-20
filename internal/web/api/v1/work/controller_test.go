package work_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"go-exam/internal/di"
	"go-exam/internal/domain/user"
)

func TestWorkAPI(t *testing.T) {
	c := di.NewTestContainer()
	srv := c.NewTestServer()
	defer srv.Close()

	// Create user
	// ⭐ repo에 seed 넣기
	c.UserRepo.Create(user.User{
		ID:     "u1",
		Name:   "mj",
		Active: true,
	})

	var created map[string]any

	body := []byte(`{"user_id":"u1","title":"first work"}`)
	res, _ := http.Post(srv.URL+"/api/v1/work", "application/json", bytes.NewBuffer(body))

	json.NewDecoder(res.Body).Decode(&created)

	if created["title"] != "first work" {
		t.Fatalf("expected first work, got %v", created["title"])
	}
}
