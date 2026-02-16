package controllers

import (
	"fmt"

	"net/http"
	"sqas/package/helpers"
	"sqas/package/lang"
	"sqas/package/log"

	"github.com/labstack/echo/v4"
)

func CustomHTTPErrorHandler(err error, c echo.Context) {

	code := http.StatusInternalServerError
	if he, ok := err.(*echo.HTTPError); ok {
		code = he.Code
	} else {
		code = 500
		helpers.SetErrorMessage(c, lang.Trans("error.unexpected_error"))
		//c.Redirect(http.StatusSeeOther, "/sqastz/home")
		errorPage := fmt.Sprintf("/errors/views/%v.html", code)
		log.Errorf("error occured while handling the request: %v code: %v", err.Error(), code)
		c.Render(code, errorPage, nil)
	}
	if code == 401 {
		helpers.SetErrorMessage(c, lang.Trans("error.unauthorized"))
		c.Redirect(http.StatusSeeOther, "/auth/sqastz/login")
	}
	if code == 500 {
		helpers.SetErrorMessage(c, lang.Trans("error.unexpected_error"))
		//c.Redirect(http.StatusSeeOther, "/sqastz/home")
		errorPage := fmt.Sprintf("/errors/views/%v.html", code)
		log.Errorf("error occured while handling the request: %v code: %v", err.Error(), code)
		c.Render(code, errorPage, nil)
	}
	if code == 0 {
		helpers.SetErrorMessage(c, lang.Trans("error.unauthorized"))
		c.Redirect(http.StatusSeeOther, "/auth/sqastz/login")
	}

}
