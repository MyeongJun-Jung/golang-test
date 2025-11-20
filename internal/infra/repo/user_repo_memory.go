package repo

import (
	"errors"
	"go-exam/internal/domain/user"
)

type UserRepo struct {
	data map[string]user.User
}

func NewUserRepo() *UserRepo {
	return &UserRepo{data: map[string]user.User{}}
}

func (r *UserRepo) Create(u user.User) error {
	r.data[u.ID] = u
	return nil
}

func (r *UserRepo) GetByID(id string) (user.User, error) {
	v, ok := r.data[id]
	if !ok {
		return user.User{}, errors.New("not found")
	}
	return v, nil
}
