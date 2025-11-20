package user_test

import (
	"testing"

	"go-exam/internal/domain/user"
	"go-exam/internal/infra/repo"
)

func TestUserService_CreateAndGet(t *testing.T) {
	r := repo.NewUserRepo()
	svc := user.NewService(r)

	u, err := svc.CreateUser("mj")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got, err := svc.GetUser(u.ID)
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}

	if got.ID != u.ID {
		t.Fatalf("expected %s, got %s", u.ID, got.ID)
	}
}
