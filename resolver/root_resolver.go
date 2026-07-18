package resolver

type rootResolver struct{}

func NewRoot() *rootResolver {
	return &rootResolver{}
}

func (r *rootResolver) Query() *queryResolver {
	return &queryResolver{}
}
