package controllers

import (
	"net/http"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"backend/internal/models"
)

type TaskController struct {
	BaseController[models.Task]
}

func NewTaskController(rgroup *gin.RouterGroup, db *gorm.DB) *TaskController {
	c := &TaskController{
		BaseController: BaseController[models.Task]{DB: db},
	}

	rgroup.GET("", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		q := c.DB.Model(new(models.Task))
		id := ctx.Query("group_id")
		if len(id) > 0 {
			q = q.Where("group_id = ?", id)
		}

		var items []models.Task
		q = q.Preload("Executor")
		q = q.Preload("Group")

		if err := q.Find(&items).Error; err != nil {
			return err
		}

		ctx.JSON(http.StatusOK, gin.H{
			"items": items,
		})
		return nil
	}))

	rgroup.GET("/:id", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		var item models.Task
		
			
		if err := c.DB.First(&item, "id = ?", ctx.Param("id")).Error; err != nil {
			return err
		}
	
		ctx.JSON(http.StatusOK, item)
		return nil
	}))

	rgroup.POST("", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		item := new(models.Task)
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
		var item models.Task
		if err := c.DB.First(&item, "id = ?", ctx.Param("id")).Error; err != nil {
			return err
		}

		patch := new(models.Task)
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
		var item models.Task
		if err := c.DB.First(&item, "id = ?", ctx.Param("id")).Error; err != nil {
			return errors.New("запись не найдена")
		}

		item.UpdatedByID = &uid

		result := c.DB.Delete(new(models.Task), "id = ?", ctx.Param("id"))
		if result.Error != nil {
			return result.Error
		}

		ctx.JSON(http.StatusOK, gin.H{"deleted": true})

		return c.AuditWrite(item.ID, uid, "Удаление")
	}))
	return c
}
