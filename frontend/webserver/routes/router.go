package routes

import (
	"sqas/frontend/webserver/middlewares"

	"sqas/frontend/webserver/systems/sqas"
	"sqas/package/validator"

	"github.com/labstack/echo/v4"
)

// Routers function
func Routers(app *echo.Echo) {
	//Common middleware
	app.Use(middlewares.Cors())
	app.Use(middlewares.Gzip())
	app.Use(middlewares.Logger(true))
	app.Use(middlewares.Secure())
	app.Use(middlewares.Recover())
	app.Use(middlewares.LangContext())
	app.Use(middlewares.Session())

	//initialize custom validator
	app.Validator = validator.GetValidator()

	// register static all static routes here
	app.Static("/css", "./webserver/public/css")
	app.Static("/adminlte", "./webserver/public/adminlte")
	app.Static("/images", "./webserver/public/images")
	app.Static("/downloads", "./webserver/public/downloads")
	app.Static("/js", "./webserver/public/js")
	app.Static("/tmp", "./.storage/tmp/")

	//web routers
	sqas.LookupRouters(app)

}
