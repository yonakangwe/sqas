/**
 * @author Warda Faraj Islam
 * @email islamwarda224@gmail.com
 * @create date 2024-03-25 16:13:01
 * @modify date 2024-03-25 16:13:01
 * @desc [description]
 */

package role

import (
	"net/http"
	"sqas/frontend/webserver/systems"
	"sqas/package/helpers"
	"sqas/package/log"
	"sqas/package/models"

	"github.com/labstack/echo/v4"
)

type Service struct{}

func NewService() UseCase {
	return &Service{}
}

func (s *Service) ListRole(c echo.Context) ([]*models.Role, int) {
	endPoint := "/role/list"
	resp, err := systems.LibraryClient.Post(c, endPoint, nil)
	if err != nil || resp == nil {
		log.Errorf("unexpected error occurred while processing your request: %v", err)
		return []*models.Role{}, http.StatusInternalServerError
	}
	if resp.Code == http.StatusInternalServerError {
		log.Errorf("unexpected error occurred while processing your request: %v", err)
		return []*models.Role{}, http.StatusInternalServerError
	}

	var roles []*models.Role
	helpers.Decode(resp.Data, &roles)
	return roles, resp.Code
}

func (s *Service) GetRole(c echo.Context, id *models.ID) (*models.Role, int) {
	endPoint := "/role/show"
	resp, err := systems.LibraryClient.Post(c, endPoint, id)
	if err != nil || resp == nil {
		log.Errorf("unexpected error occurred while processing your request: %v", err)
		return &models.Role{}, http.StatusInternalServerError
	}
	if resp.Code == http.StatusInternalServerError {
		log.Errorf("unexpected error occurred while processing your request: %v", err)
		return &models.Role{}, http.StatusInternalServerError
	}
	var role *models.Role
	helpers.Decode(resp.Data, &role)
	return role, resp.Code
}

func (s *Service) CreateRole(c echo.Context, role *models.Role) (int, string) {
	endPoint := "/role/create"
	userID := int32(1)
	role.CreatedBy = userID

	resp, err := systems.LibraryClient.Post(c, endPoint, role)
	if err != nil || resp == nil {
		log.Errorf("unexpected error occurred while processing your request: %v", err)
		return http.StatusInternalServerError, resp.Message
	}
	if resp.Code == http.StatusInternalServerError {
		log.Errorf("unexpected error occurred while processing your request: %v", err)
		return http.StatusInternalServerError, resp.Message
	}
	return resp.Code, resp.Message
}

func (s *Service) UpdateRole(c echo.Context, role *models.Role) (int, string) {
	endPoint := "/role/update"
	userID := int32(1)
	role.UpdatedBy = userID
	resp, err := systems.LibraryClient.Post(c, endPoint, role)
	if err != nil || resp == nil {
		log.Errorf("unexpected error occurred while processing your request: %v", err)
		return http.StatusInternalServerError, resp.Message
	}
	if resp.Code == http.StatusInternalServerError {
		log.Errorf("unexpected error occurred while processing your request: %v", err)
		return http.StatusInternalServerError, resp.Message
	}
	return resp.Code, resp.Message
}

func (s *Service) SoftDeleteRole(c echo.Context, id *models.DeletedBy) int {
	endPoint := "/role/delete"
	resp, err := systems.LibraryClient.Post(c, endPoint, id)
	if err != nil || resp == nil {
		log.Errorf("unexpected error occurred while processing your request: %v", err)
		return http.StatusInternalServerError
	}
	if resp.Code == http.StatusInternalServerError {
		log.Errorf("unexpected error occurred while processing your request: %v", err)
		return http.StatusInternalServerError
	}
	return resp.Code
}

func (s *Service) HardDeleteRole(c echo.Context, id *models.ID) int {
	endPoint := "/role/destroy"
	resp, err := systems.LibraryClient.Post(c, endPoint, id)
	if err != nil || resp == nil {
		log.Errorf("unexpected error occurred while processing your request: %v", err)
		return http.StatusInternalServerError
	}
	if resp.Code == http.StatusInternalServerError {
		log.Errorf("unexpected error occurred while processing your request: %v", err)
		return http.StatusInternalServerError
	}
	return resp.Code
}
