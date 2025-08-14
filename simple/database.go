package simple

type Database struct {
	Name string
}

type DatabasePostgresSQL Database
type DatabaseMongoDB Database

// INFO: Provider
func NewDatabaseMongoDB() *DatabasePostgresSQL {
	return &DatabasePostgresSQL{Name: "MongoDB"}
}

// INFO: Provider
func NewDatabasePostgresSQL() *DatabaseMongoDB {
	return &DatabaseMongoDB{Name: "PostgresSQL"}
}

type DatabaseRepository struct {
	DatabasePostgresSQL *DatabasePostgresSQL
	DatabaseMongoDB     *DatabaseMongoDB
}

// INFO: Provider
func NewDatabaseRepository(databasePostgresSQL *DatabasePostgresSQL, databaseMongoDB *DatabaseMongoDB) *DatabaseRepository {
	return &DatabaseRepository{DatabasePostgresSQL: databasePostgresSQL, DatabaseMongoDB: databaseMongoDB}
}
