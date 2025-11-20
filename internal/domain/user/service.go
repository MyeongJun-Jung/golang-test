package user

type Service interface {
	CreateUser(name string) (User, error)
	GetUser(id string) (User, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) CreateUser(name string) (User, error) {
	u := User{
		ID:     "u1",
		Name:   name,
		Active: true,
	}
	err := s.repo.Create(u)
	return u, err
}

func (s *service) GetUser(id string) (User, error) {
	return s.repo.GetByID(id)
}
