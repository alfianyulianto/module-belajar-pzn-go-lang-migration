package simple

type FooRepository struct {
}

// INFO: Provider
func NewFooRepository() *FooRepository {
	return &FooRepository{}
}

type FooService struct {
	FooRepository *FooRepository
}

// INFO: Provider
func NewFooService(fooRepository *FooRepository) *FooService {
	return &FooService{FooRepository: fooRepository}
}
