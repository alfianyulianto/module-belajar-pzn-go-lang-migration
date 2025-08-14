package simple

type BarRepository struct {
}

// INFO: Provider
func NewBarRepository() *BarRepository {
	return &BarRepository{}
}

type BarService struct {
	BarRepository *BarRepository
}

// INFO: Provider
func NewBarService(barRepository *BarRepository) *BarService {
	return &BarService{BarRepository: barRepository}
}
