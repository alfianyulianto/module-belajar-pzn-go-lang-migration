package test

import (
	"github.com/stretchr/testify/assert"
	"testing"

	"belajar-golang-database-migration/simple"
)

func TestSimpleServiceError(t *testing.T) {
	simpleService, err := simple.InitializedService(true)
	assert.Nil(t, simpleService)
	assert.NotNil(t, err)
}

func TestSimpleServiceSuccess(t *testing.T) {
	simpleService, err := simple.InitializedService(false)
	assert.Equal(t, simpleService, &simple.SimpleService{
		&simple.SimpleRepository{
			Error: false,
		},
	})
	assert.NotNil(t, simpleService)
	assert.Nil(t, err)
}
