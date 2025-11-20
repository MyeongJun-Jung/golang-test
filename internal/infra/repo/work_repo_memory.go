package repo

import (
	"errors"
	"go-exam/internal/domain/work"
)

type WorkRepo struct {
	data map[string]work.Work
}

func NewWorkRepo() *WorkRepo {
	return &WorkRepo{data: map[string]work.Work{}}
}

func (r *WorkRepo) Create(w work.Work) error {
	r.data[w.ID] = w
	return nil
}

func (r *WorkRepo) GetByID(id string) (work.Work, error) {
	v, ok := r.data[id]
	if !ok {
		return work.Work{}, errors.New("not found")
	}
	return v, nil
}
