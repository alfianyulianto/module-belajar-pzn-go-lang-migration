package simple

import "errors"

type SimpleRepository struct {
	Error bool
}

// INFO: kode Provider
func NewSimpleRepository(isError bool) *SimpleRepository {
	return &SimpleRepository{
		Error: isError,
	}
}

type SimpleService struct {
	*SimpleRepository
}

// INFO: kode Provider
// INFO: standar di golang ketika return ada 2 yaitu objecta dan error
func NewSimpleService(simpleRepository *SimpleRepository) (*SimpleService, error) {
	if simpleRepository.Error {
		return nil, errors.New("failed create service")
	} else {
		return &SimpleService{SimpleRepository: simpleRepository}, nil
	}
}
