package repo_test

import (
	"testing"

	"go-exam/internal/domain/user"
	"go-exam/internal/infra/repo"
)

func TestUserRepo(t *testing.T) {
	r := repo.NewUserRepo()

	u := user.User{ID: "u1", Name: "mj"}
	if err := r.Create(u); err != nil {
		t.Fatalf("unexpected: %v", err)
	}

	got, err := r.GetByID("u1")
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}

	if got.Name != "mj" {
		t.Fatalf("expected mj, got %s", got.Name)
	}
}
