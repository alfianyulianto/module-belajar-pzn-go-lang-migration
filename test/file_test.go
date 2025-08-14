package test

import (
	"github.com/stretchr/testify/assert"
	"testing"

	"belajar-golang-database-migration/simple"
)

func TestConnection(t *testing.T) {
	connection, cleanup := simple.InitializedConnection("Database")
	assert.NotNil(t, connection)

	cleanup()
}
