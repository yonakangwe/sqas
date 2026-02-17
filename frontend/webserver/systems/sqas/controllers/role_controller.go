/**
 * @author Warda Faraj Islam
 * @email islamwarda224@gmail.com
 * @create date 2024-03-25 17:06:43
 * @modify date 2024-03-25 17:06:43
 * @desc [description]
 */

package controllers

import (
	"net/http"

	"sqas/frontend/services/usecase/role"
	"sqas/package/helpers"
	"sqas/package/lang"
	"sqas/package/log"
	"sqas/package/models"
	"sqas/package/util"
	"strconv"

	"github.com/labstack/echo/v4"
)

const roleViewPath = "/sqas/views/role/"

func ListRole(c echo.Context) error {
	service := role.NewService()
	roles, errCode := service.ListRole(c)
	if errCode != http.StatusOK {
		return echo.NewHTTPError(errCode)
	}
	data := helpers.Map{
		"data": roles,
	}

	return c.Render(http.StatusOK, roleViewPath+"index", helpers.Serve(c, data))
}

func CreateRole(c echo.Context) error {
	data := helpers.Map{}
	return c.Render(http.StatusOK, roleViewPath+"create", helpers.Serve(c, data))
}

func StoreRole(c echo.Context) error {
	data := models.Role{}
	if err := c.Bind(&data); util.IsError(err) {
		log.Errorf("error binding role: %v", err)
		return echo.NewHTTPError(http.StatusInternalServerError)
	}

	if err := c.Validate(data); util.IsError(err) {
		log.Errorf("error validating role: %v", err)
		return echo.NewHTTPError(http.StatusInternalServerError)
	}
	service := role.NewService()
	respCode, respMessage := service.CreateRole(c, &data)

	if respCode != http.StatusCreated {
		return echo.NewHTTPError(respCode)
	}

	switch respMessage {
	case "role is not found":
		helpers.SetErrorMessage(c, lang.Trans("role.no_role"))
	case "role already exists":
		helpers.SetInfoMessage(c, lang.Trans("role.model_exists"))
	default:
		helpers.SetInfoMessage(c, lang.Trans("role.model_was_added"))
	}
	return c.Redirect(http.StatusSeeOther, "/library/role/list")
}

func ShowRole(c echo.Context) error {
	Id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Errorf("error parsing role id: %v", err)
		return echo.NewHTTPError(http.StatusInternalServerError)
	}

	id := models.ID{
		ID: int32(Id),
	}

	if err := c.Validate(id); util.IsError(err) {
		log.Errorf("error validating role: %v", err)
		return echo.NewHTTPError(http.StatusInternalServerError)
	}

	service := role.NewService()
	role, errCode := service.GetRole(c, &id)
	if errCode != http.StatusOK {
		return echo.NewHTTPError(errCode)
	}

	data := helpers.Map{
		"data": role,
	}
	return c.Render(http.StatusOK, roleViewPath+"show", helpers.Serve(c, data))
}

func EditRole(c echo.Context) error {
	Id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Errorf("error parsing role id: %v", err)
		return echo.NewHTTPError(http.StatusInternalServerError)
	}

	id := models.ID{
		ID: int32(Id),
	}

	if err := c.Validate(id); util.IsError(err) {
		log.Errorf("error validating role: %v", err)
		return echo.NewHTTPError(http.StatusInternalServerError)
	}

	service := role.NewService()
	role, errCode := service.GetRole(c, &id)
	if errCode != http.StatusOK {
		return echo.NewHTTPError(errCode)
	}

	data := helpers.Map{
		"data": role,
	}
	return c.Render(http.StatusOK, roleViewPath+"edit", helpers.Serve(c, data))
}

func UpdateRole(c echo.Context) error {
	data := models.Role{}
	if err := c.Bind(&data); util.IsError(err) {
		log.Errorf("error binding role: %v", err)
		return echo.NewHTTPError(http.StatusInternalServerError)
	}
	if err := c.Validate(data); util.IsError(err) {
		log.Errorf("error validating role: %v", err)
		return echo.NewHTTPError(http.StatusInternalServerError)
	}

	service := role.NewService()
	respCode, respMessage := service.UpdateRole(c, &data)
	if respCode != http.StatusAccepted {
		return echo.NewHTTPError(respCode)
	}

	switch respMessage {
	case "role is not found":
		helpers.SetErrorMessage(c, lang.Trans("role.no_role"))
	case "role already exists":
		helpers.SetInfoMessage(c, lang.Trans("role.model_exists"))
	default:
		helpers.SetInfoMessage(c, lang.Trans("role.model_was_updated"))
	}
	return c.Redirect(http.StatusSeeOther, "/library/role/list")
}

func DeleteRole(c echo.Context) error {
	Id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Errorf("error parsing role id: %v", err)
		return echo.NewHTTPError(http.StatusInternalServerError)
	}

	userID := int32(1)
	id := models.DeletedBy{
		ID:        int32(Id),
		DeletedBy: userID,
	}
	if err := c.Validate(id); util.IsError(err) {
		log.Errorf("error validating absenteeism type: %v", err)
		return echo.NewHTTPError(http.StatusInternalServerError)
	}

	service := role.NewService()
	errCode := service.SoftDeleteRole(c, &id)
	if errCode != http.StatusOK {
		return echo.NewHTTPError(errCode)
	}

	helpers.SetInfoMessage(c, lang.Trans("role.model_was_deleted"))
	return c.Redirect(http.StatusSeeOther, "/library/role/list")

}
