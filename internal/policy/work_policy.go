package policy

import (
	"errors"
	"go-exam/internal/domain/user"
)

type WorkPolicy struct {
	UserRepo user.Repository
}

func NewWorkPolicy(userRepo user.Repository) *WorkPolicy {
	return &WorkPolicy{UserRepo: userRepo}
}

func (p *WorkPolicy) CanCreateWork(userID string) error {
	u, err := p.UserRepo.GetByID(userID)
	if err != nil {
		return errors.New("user not found")
	}
	if !u.Active {
		return errors.New("inactive user cannot create work")
	}
	return nil
}
