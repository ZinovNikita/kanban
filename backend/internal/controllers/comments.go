package controllers

import (
	"backend/internal/models"
	"backend/internal/ws"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CommentController struct {
	BaseController[models.Comment]
}

func NewCommentController(rgroup *gin.RouterGroup, db *gorm.DB, hub *ws.Hub) *CommentController {
	c := &CommentController{
		BaseController: BaseController[models.Comment]{
			DB:  db,
			Hub: hub,
		},
	}

	rgroup.GET("", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		q := c.DB.Model(new(models.Comment))
		id := ctx.Query("task_id")
		if len(id) > 0 {
			q = q.Where("task_id = ?", id)
		}

		var items []models.Comment
		q = q.Preload("CreatedBy")

		if err := q.Find(&items).Error; err != nil {
			return err
		}

		ctx.JSON(http.StatusOK, gin.H{
			"items": items,
		})
		return nil
	}))

	rgroup.POST("", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		item := new(models.Comment)
		if err := ctx.ShouldBindJSON(item); err != nil {
			return err
		}

		item.CreatedByID = &uid

		if err := c.DB.Create(item).Error; err != nil {
			return err
		}

		if err := c.DB.Preload("CreatedBy").Preload("Task").First(item, "id = ?", item.ID).Error; err != nil {
			return err
		}

		ctx.JSON(http.StatusCreated, item)

		c.Hub.SendTo(uid, "comment_created", item, *item.Task.CreatedByID, *item.Task.ExecutorID)
		return nil
	}))

	return c
}
