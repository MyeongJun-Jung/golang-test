package work

import (
	"go-exam/internal/domain/work"
	"go-exam/internal/policy"
)

type WorkUsecase struct {
	WorkService work.Service
	WorkPolicy  *policy.WorkPolicy
}

func NewWorkUsecase(w work.Service, p *policy.WorkPolicy) *WorkUsecase {
	return &WorkUsecase{w, p}
}

func (u *WorkUsecase) CreateWorkWithPolicy(userID, title string) (*work.Work, error) {

	if err := u.WorkPolicy.CanCreateWork(userID); err != nil {
		return nil, err
	}

	// domain service 호출
	w, err := u.WorkService.CreateWork(userID, title)
	if err != nil {
		return nil, err
	}

	return &w, nil
}
