//go:build wireinject
// +build wireinject

package main

import (
	"github.com/go-playground/validator/v10"
	"github.com/google/wire"
	"github.com/julienschmidt/httprouter"
	"net/http"

	"belajar-golang-database-migration/app"
	"belajar-golang-database-migration/controller"
	"belajar-golang-database-migration/middleware"
	"belajar-golang-database-migration/repository"
	"belajar-golang-database-migration/service"
)

var categorySet = wire.NewSet(
	repository.NewCategoryRepository,
	wire.Bind(new(repository.CategoryRepository), new(*repository.CategoryRepositoryImpl)),
	service.NewCategoryService, // INFO: depent ke CategoryRepository, sql.DB, Vaidator.New
	wire.Bind(new(service.CategoryService), new(*service.CategoryServiceImpl)),
	controller.NewCategoryController, //INFO: depent ke CategoryService
	wire.Bind(new(controller.CategoryController), new(*controller.CategoryControllerImpl)),
)

func InitializedServer() *http.Server {
	wire.Build(
		app.NewDB,
		validator.New,
		categorySet,
		app.NewRouter, //INFO: depent ke CategoryController

		//INFO: karena Provider NewAuthMiddleware butuh http.Handler maka kita lakukan binding interface
		wire.Bind(new(http.Handler), new(*httprouter.Router)),
		middleware.NewAuthMiddleware, //INFO: depent ke http.Handler

		NewServer, //INFO: depent ke authMiddleware
	)
	return nil
}
