package main

import (
	_ "github.com/go-sql-driver/mysql"
	"net/http"

	"belajar-golang-database-migration/helper"
	"belajar-golang-database-migration/middleware"
)

func NewServer(authMiddleware *middleware.AuthMiddleware) *http.Server {
	return &http.Server{
		Addr:    "localhost:3000",
		Handler: authMiddleware,
	}
}

func main() {
	server := InitializedServer()
	err := server.ListenAndServe()
	helper.PanicIfError(err)
}
