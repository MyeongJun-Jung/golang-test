package work_test

import (
	"testing"

	"go-exam/internal/domain/work"
	"go-exam/internal/infra/repo"
)

func TestWorkService(t *testing.T) {
	r := repo.NewWorkRepo()
	svc := work.NewService(r)

	w, err := svc.CreateWork("u1", "task1")
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}

	got, err := svc.GetWork(w.ID)
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}

	if got.ID != w.ID {
		t.Fatalf("expected %s, got %s", w.ID, got.ID)
	}
}
