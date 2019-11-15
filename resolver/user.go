package resolver

import (
	"context"
	"fmt"
	"gqlgen-clean-architecture/model"
)

func (r *queryResolver) User(ctx context.Context, id string) (*model.User, error) {
	user, err := r.userRepository.GetUser(id)
	if err != nil {
		return &model.User{}, fmt.Errorf("failed to get user: %s\n", err.Error())
	}
	return user, nil
}

func (r *mutationResolver) UpdateUser(ctx context.Context, id string) (*model.User, error) {
	panic("not implemented")
}
