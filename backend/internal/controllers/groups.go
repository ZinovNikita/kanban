package controllers

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"backend/internal/models"
)

type GroupController struct {
	BaseController[models.Group]
}

func NewGroupController(rgroup *gin.RouterGroup, db *gorm.DB) *GroupController {
	c := &GroupController{
		BaseController: *NewController[models.Group](db),
	}

	c.RegisterRoutes(rgroup)
	
	c.ListFilter = map[string]controllers.FilterRule{
		"view_id": {Column: "groups.view_id", Op: controllers.OpEq},
	}
	c.BeforeCreate = func(ctx *gin.Context, grp *models.Group) error {
		uid, err := c.CurrentUserID(ctx)
		if err != nil || uid == uuid.Nil {
			return errors.New("не авторизован")
		}

		var view models.View
		if err := db.First(&view, "id = ?", grp.ViewID).Error; err != nil {
			return errors.New("доска не найдена")
		}
		if view.OwnerID == nil || *view.OwnerID != uid {
			return errors.New("нет доступа к этой доске")
		}

		var maxPos int
		db.Model(&models.Group{}).
			Where("view_id = ?", grp.ViewID).
			Select("COALESCE(MAX(position), -1)").
			Scan(&maxPos)
		grp.Position = maxPos + 1
		return nil
	}

	return c
}
