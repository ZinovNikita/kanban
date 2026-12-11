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
		tableName := ctx.Param("model_name")
		if len(tableName) > 0 {
			q = q.Where("model_name = ?", tableName)
		} else {
			return errors.New("Не найдено")
		}
		entityID := ctx.Param("entity_id")
		if len(entityID) > 0 {
			q = q.Where("entity_id = ?", entityID)
		} else {
			return errors.New("Не найдено")
		}

		q = q.Preload("CreatedBy")
		if err := q.Find(&items).Error; err != nil {
			return err
		}

		ctx.JSON(http.StatusOK, gin.H{
			"items": items,
		})
		return nil
	}))

	return c
}
