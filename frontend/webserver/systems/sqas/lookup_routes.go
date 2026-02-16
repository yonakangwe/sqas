package sqas

import (
	"sqas/frontend/webserver/systems/sqas/controllers"

	"github.com/labstack/echo/v4"
)

func LookupRouters(app *echo.Echo) {
	/*
		|--------------------------------------------------------------------------
		| LOOK ROUTES Routes
		|--------------------------------------------------------------------------
	*/
	sqastz := app.Group("/library")
	role := sqastz.Group("/role")
	{
		role.GET("/show/:id", controllers.ShowRole)
		role.GET("/list", controllers.ListRole)
		role.GET("/create", controllers.CreateRole)
		role.POST("/store", controllers.StoreRole)
		role.GET("/edit/:id", controllers.EditRole)
		role.POST("/update", controllers.UpdateRole)
		role.GET("/delete/:id", controllers.DeleteRole)
	}
}
