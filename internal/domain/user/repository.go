package user

type Repository interface {
	Create(u User) error
	GetByID(id string) (User, error)
}
