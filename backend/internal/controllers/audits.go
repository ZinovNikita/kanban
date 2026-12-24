package controllers

import (
	"backend/internal/models"
	"backend/internal/ws"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AuditController struct {
	BaseController[models.Audit]
}

func NewAuditController(rgroup *gin.RouterGroup, db *gorm.DB, hub *ws.Hub) *AuditController {
	c := &AuditController{
		BaseController: BaseController[models.Audit]{
			DB:  db,
			Hub: hub,
		},
	}

	rgroup.GET("/:model_name/:entity_id", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		q := c.DB.Model(new(models.Audit))
		var items []models.Audit
		modelName := ctx.Param("model_name")
		if len(modelName) == 0 {
			return errors.New("Не найдено")
		}
		entityID, err := uuid.Parse(ctx.Param("entity_id"))
		if err != nil {
			return errors.New("Не найдено")
		}

		switch modelName {
		case "Task":
			if !models.HasTaskAccess(c.DB, entityID, uid) {
				return errors.New("Нет доступа")
			}
		case "View":
			var view models.View
			if err := c.DB.Scopes(models.AccessibleViews(uid)).First(&view, "views.id = ?", entityID).Error; err != nil {
				return errors.New("Нет доступа")
			}
		case "Group":
			var group models.Group
			if err := c.DB.Scopes(models.AccessibleGroups(uid)).First(&group, "groups.id = ?", entityID).Error; err != nil {
				return errors.New("Нет доступа")
			}
		case "User":
			if uid != entityID {
				return errors.New("Нет доступа")
			}
		}
		if err := q.Preload("CreatedBy").Where("model_name = ? AND entity_id = ?", modelName, entityID).Find(&items).Error; err != nil {
			return err
		}

		ctx.JSON(http.StatusOK, gin.H{
			"items": items,
		})
		return nil
	}))

	return c
}
