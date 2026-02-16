/**
 * @author Warda Faraj Islam
 * @email islamwarda224@gmail.com
 * @create date 2024-03-25 16:13:12
 * @modify date 2024-03-25 16:13:12
 * @desc [description]
 */

package role

import (
	"sqas/package/models"

	"github.com/labstack/echo/v4"
)

type UseCase interface {
	ListRole(c echo.Context) ([]*models.Role, int)
	GetRole(c echo.Context, id *models.ID) (*models.Role, int)
	CreateRole(c echo.Context, data *models.Role) (int, string)
	UpdateRole(c echo.Context, data *models.Role) (int, string)
	SoftDeleteRole(c echo.Context, id *models.DeletedBy) int
	HardDeleteRole(c echo.Context, id *models.ID) int
}
