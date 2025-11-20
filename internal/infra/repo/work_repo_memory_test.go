package repo_test

import (
	"testing"

	"go-exam/internal/domain/work"
	"go-exam/internal/infra/repo"
)

func TestWorkRepo(t *testing.T) {
	r := repo.NewWorkRepo()

	w := work.Work{ID: "w1", UserID: "u1", Title: "task1"}
	if err := r.Create(w); err != nil {
		t.Fatalf("unexpected: %v", err)
	}

	got, err := r.GetByID("w1")
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}

	if got.Title != "task1" {
		t.Fatalf("expected task1, got %s", got.Title)
	}
}
