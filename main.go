package main

import (
	"fmt"
	"github.com/go-playground/validator/v10"
	_ "github.com/go-sql-driver/mysql"
	"meliocool/go-restapi/app"
	"meliocool/go-restapi/controller"
	"meliocool/go-restapi/helper"
	"meliocool/go-restapi/middleware"
	"meliocool/go-restapi/repository"
	"meliocool/go-restapi/service"
	"net/http"
)

func main() {

	db := app.NewDB()

	validate := validator.New()

	categoryRepository := repository.NewCategoryRepository()
	categoryService := service.NewCategoryService(categoryRepository, db, validate)
	categoryController := controller.NewCategoryController(categoryService)

	router := app.NewRouter(categoryController)

	server := http.Server{
		Addr:    "localhost:3000",
		Handler: middleware.NewAuthMiddleware(router),
	}

	fmt.Println("Server up and Running!")
	err := server.ListenAndServe()
	helper.PanicIfError(err)

}
