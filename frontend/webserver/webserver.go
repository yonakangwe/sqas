package webserver

import (
	"encoding/json"
	"fmt"
	"os"
	"sqas/frontend/config"
	"sqas/frontend/webserver/routes"
	"sqas/frontend/webserver/systems"
	"sqas/frontend/webserver/systems/errors/controllers"
	"sqas/package/helpers"
	"sqas/package/log"
	"sqas/package/util"

	"github.com/labstack/echo/v4"
)

// StartWebserver starts a webserver
func StartWebserver() {
	// Echo instance
	e := echo.New()

	e.Renderer = Renderer()

	//Disable echo banner
	e.HideBanner = true

	e.HTTPErrorHandler = controllers.CustomHTTPErrorHandler
	// Routes
	routes.Routers(e)

	//Init cache
	helpers.Init()
	systems.Init()

	//Remove this in production
	e.Debug = false

	cfg, err := config.New()
	if err != nil {
		log.Errorf("error getting config: %v", err)
	}
	generateRoutes(e)
	address := fmt.Sprintf("%v:%v", cfg.WebServer.Host, cfg.WebServer.Port)
	e.Logger.Fatal(e.Start(address))
}

func generateRoutes(e *echo.Echo) {
	path, _ := os.Getwd()
	path = path + "/.storage/routes/routes.json"

	data, err := json.MarshalIndent(e.Routes(), "", "  ")
	if !util.IsError(err) {
		os.WriteFile(path, data, 0644)
	}
}
