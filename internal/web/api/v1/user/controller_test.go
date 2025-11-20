package user_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"go-exam/internal/di"
)

func TestUserAPI(t *testing.T) {
	c := di.NewTestContainer()
	srv := c.NewTestServer()
	defer srv.Close()

	// Create user
	body := []byte(`{"name":"mj"}`)
	res, _ := http.Post(srv.URL+"/api/v1/user", "application/json", bytes.NewBuffer(body))

	var created map[string]any
	json.NewDecoder(res.Body).Decode(&created)

	if created["name"] != "mj" {
		t.Fatalf("expected mj, got %v", created["name"])
	}
}
