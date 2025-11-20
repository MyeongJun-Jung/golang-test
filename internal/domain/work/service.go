package work

type Service interface {
	CreateWork(userID, title string) (Work, error)
	GetWork(id string) (Work, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) CreateWork(userID, title string) (Work, error) {
	w := Work{
		ID:     "w1",
		UserID: userID,
		Title:  title,
	}
	err := s.repo.Create(w)
	return w, err
}

func (s *service) GetWork(id string) (Work, error) {
	return s.repo.GetByID(id)
}
