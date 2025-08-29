package app

import (
	"github.com/julienschmidt/httprouter"
	"meliocool/go-restapi/controller"
	"meliocool/go-restapi/exception"
)

func NewRouter(categoryController controller.CategoryController) *httprouter.Router {
	router := httprouter.New()

	noId := "/api/categories"
	hasId := "/api/categories/:categoryId"

	router.POST(noId, categoryController.Create)
	router.GET(noId, categoryController.FindAll)
	router.GET(hasId, categoryController.FindById)
	router.PUT(hasId, categoryController.Update)
	router.DELETE(hasId, categoryController.Delete)

	router.PanicHandler = exception.ErrorHandler

	return router
}
