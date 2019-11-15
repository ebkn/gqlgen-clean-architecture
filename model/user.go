package model

type UserRepository interface {
	GetUser(id string) (*User, error)
}

func NewUserRepository() UserRepository {
	return &userRepository{}
}

type userRepository struct{}

func (r *userRepository) GetUser(id string) (*User, error) {
	return &User{}, nil
}

type User struct {
	ID      int
	Name    string
	Profile string
}
