package work

type Repository interface {
	Create(w Work) error
	GetByID(id string) (Work, error)
}
