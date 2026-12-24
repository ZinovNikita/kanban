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

type AccessController struct {
	BaseController[models.Access]
}

func NewAccessController(rgroup *gin.RouterGroup, db *gorm.DB, hub *ws.Hub) *AccessController {
	c := &AccessController{
		BaseController: BaseController[models.Access]{
			DB:  db,
			Hub: hub,
		},
	}

	rgroup.GET("", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		q := c.DB.Model(new(models.Access))
		var items []models.Access

		viewID, errV := uuid.Parse(ctx.Query("view_id"))
		userID, errU := uuid.Parse(ctx.Query("user_id"))
		if errV != nil && errU != nil {
			return errV
		}
		if errV == nil {
			q = q.Where("view_id = ?", viewID).Preload("User")
		}
		if errU == nil {
			q = q.Where("user_id = ?", userID).Preload("View")
		}

		if err := q.Find(&items).Error; err != nil {
			return err
		}

		ctx.JSON(http.StatusOK, gin.H{
			"items": items,
		})
		return nil
	}))

	rgroup.GET("/:id", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		var item models.Access
		if err := c.DB.First(&item, "id = ?", ctx.Param("id")).Error; err != nil {
			return errors.New("запись не найдена")
		}
		ctx.JSON(http.StatusOK, item)
		return nil
	}))

	rgroup.POST("", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		item := new(models.Access)
		if err := ctx.ShouldBindJSON(item); err != nil {
			return err
		}

		var view models.View
		if err := c.DB.First(&view, "id = ?", item.ViewID).Error; err != nil {
			return err
		}
		if view.CreatedByID == (*uuid.UUID)(item.UserID[:]) {
			return errors.New("Владелец не может быть участником")
		}

		item.CreatedByID = &uid

		if err := c.DB.Create(item).Error; err != nil {
			return err
		}

		ctx.JSON(http.StatusCreated, item)
		return nil
	}))

	rgroup.DELETE("/:id", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		var item models.Access
		if err := c.DB.First(&item, "id = ?", ctx.Param("id")).Error; err != nil {
			return errors.New("запись не найдена")
		}

		item.UpdatedByID = &uid

		result := c.DB.Delete(new(models.Access), "id = ?", ctx.Param("id"))
		if result.Error != nil {
			return result.Error
		}

		ctx.JSON(http.StatusOK, gin.H{"deleted": true})
		return nil
	}))

	return c
}
