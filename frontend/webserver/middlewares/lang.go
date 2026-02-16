package middlewares

import (
	"sqas/package/lang"

	"github.com/labstack/echo/v4"
)

func LangContext() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			emailAddress := ""
			if emailAddress != "" {
				lang.SetLangContextResolver(func() string {
					return emailAddress
				})
				defer lang.SetLangContextResolver(nil)
			}
			return next(c)
		}
	}
}
