package simple

type FooBarService struct {
	*FooService
	*BarService
}

// INFO: Provider
func NewFooBarService(fooService *FooService, barService *BarService) *FooBarService {
	return &FooBarService{FooService: fooService, BarService: barService}
}
