package controllers

import (
	"net/http"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"backend/internal/models"
)

type ViewController struct {
	BaseController[models.View]
}

func NewViewController(rgroup *gin.RouterGroup, db *gorm.DB) *ViewController {
	c := &ViewController{
		BaseController: BaseController[models.View]{DB: db},
	}

	rgroup.GET("", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		q := c.DB.Model(new(models.View))
		name := ctx.Query("name")
		if len(name) > 0 {
			q = q.Where("name ilike '%'||?||'%'", name)
		}
		id := ctx.Query("created_by_id")
		if len(id) > 0 {
			q = q.Where("created_by_id = ?", id)
		}

		var items []models.View
		if err := q.Find(&items).Error; err != nil {
			return err
		}

		ctx.JSON(http.StatusOK, gin.H{
			"items": items,
			"meta": gin.H{
				"total": len(items),
			},
		})
		return nil
	}))

	rgroup.GET("/:id", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		var item models.View
		if err := c.DB.First(&item, "id = ?", ctx.Param("id")).Error; err != nil {
			return errors.New("запись не найдена")
		}
		ctx.JSON(http.StatusOK, item)
		return nil
	}))

	rgroup.POST("", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		item := new(models.View)
		if err := ctx.ShouldBindJSON(item); err != nil {
			return err
		}

		item.CreatedByID = &uid

		if err := c.DB.Create(item).Error; err != nil {
			return err
		}

		ctx.JSON(http.StatusCreated, item)

		return c.AuditWrite(item.ID, uid, "Создание")
	}))

	rgroup.PUT("/:id", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		var item models.View
		if err := c.DB.First(&item, "id = ?", ctx.Param("id")).Error; err != nil {
			return err
		}

		patch := new(models.View)
		if err := ctx.ShouldBindJSON(patch); err != nil {
			return err
		}

		item.UpdatedByID = &uid

		if err := c.DB.Model(&item).Updates(patch).Error; err != nil {
			return err
		}

		ctx.JSON(http.StatusOK, item)

		return c.AuditWrite(item.ID, uid, "Изменение")
	}))

	rgroup.DELETE("/:id", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		var item models.View
		if err := c.DB.First(&item, "id = ?", ctx.Param("id")).Error; err != nil {
			return errors.New("запись не найдена")
		}

		item.UpdatedByID = &uid

		result := c.DB.Delete(new(models.View), "id = ?", ctx.Param("id"))
		if result.Error != nil {
			return result.Error
		}

		ctx.JSON(http.StatusOK, gin.H{"deleted": true})

		return c.AuditWrite(item.ID, uid, "Удаление")
	}))

	return c
}

