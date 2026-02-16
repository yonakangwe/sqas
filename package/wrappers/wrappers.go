package wrappers

import (
	"sqas/package/models"

	"github.com/labstack/echo/v4"
)

type ResponseData struct {
	Code       int                `json:"code"`
	Error      string             `json:"error,omitempty"`
	Message    string             `json:"message,omitempty"`
	Pagination *models.Pagination `json:"pagination,omitempty"`
	Data       interface{}        `json:"data,omitempty"`
}

func Response(c echo.Context, statusCode int, data interface{}) error {
	return c.JSON(statusCode, ResponseData{
		Code: statusCode,
		Data: data,
	})
}

func MessageResponse(c echo.Context, statusCode int, message string) error {
	return c.JSON(statusCode, ResponseData{
		Code:    statusCode,
		Message: message,
	})
}

func ErrorResponse(c echo.Context, statusCode int, err string) error {
	return c.JSON(statusCode, ResponseData{
		Code:  statusCode,
		Error: err,
	})
}

func PaginationResponse(c echo.Context, statusCode int, data interface{}, pagination *models.Pagination) error {
	rd := ResponseData{
		Code:       statusCode,
		Message:    "Success",
		Pagination: pagination,
		Data:       data,
	}
	return c.JSON(statusCode, rd)
}
