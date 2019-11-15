//go:generate go run github.com/99designs/gqlgen

package resolver

import (
	"gqlgen-clean-architecture/generated"
	"gqlgen-clean-architecture/model"
)

type (
	resolver struct {
		userRepository model.UserRepository
	}

	queryResolver    struct{ *resolver }
	mutationResolver struct{ *resolver }
)

func NewResolver() *resolver {
	r := resolver{}
	return &r
}

func (r *resolver) Query() generated.QueryResolver {
	return &queryResolver{}
}

func (r *resolver) Mutation() generated.MutationResolver {
	return &mutationResolver{}
}
