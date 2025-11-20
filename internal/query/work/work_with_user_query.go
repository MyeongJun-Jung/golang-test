package workquery

import (
	"go-exam/internal/domain/user"
	"go-exam/internal/domain/work"
)

type WorkWithUserDTO struct {
	WorkID   string `json:"work_id"`
	Title    string `json:"title"`
	UserID   string `json:"user_id"`
	UserName string `json:"user_name"`
	Active   bool   `json:"active"`
}

type WorkWithUserQuery struct {
	WorkRepo work.Repository
	UserRepo user.Repository
}

func NewWorkWithUserQuery(w work.Repository, u user.Repository) *WorkWithUserQuery {
	return &WorkWithUserQuery{w, u}
}

func (q *WorkWithUserQuery) Find(id string) (*WorkWithUserDTO, error) {
	w, err := q.WorkRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	u, err := q.UserRepo.GetByID(w.UserID)
	if err != nil {
		return nil, err
	}

	return &WorkWithUserDTO{
		WorkID:   w.ID,
		Title:    w.Title,
		UserID:   u.ID,
		UserName: u.Name,
		Active:   u.Active,
	}, nil
}
