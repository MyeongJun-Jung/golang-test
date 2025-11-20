package web_test

import (
	"net/http"
	"testing"

	"go-exam/internal/di"
)

func TestRouter(t *testing.T) {
	c := di.NewTestContainer()
	srv := c.NewTestServer()
	defer srv.Close()

	res, _ := http.Get(srv.URL + "/api/v1/user?id=none")

	if res.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", res.StatusCode)
	}
}
