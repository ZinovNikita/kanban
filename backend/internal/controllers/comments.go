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
		taskID, err := uuid.Parse(ctx.Query("task_id"))
		if err != nil {
			return err
		}
		if !models.HasTaskAccess(c.DB, taskID, uid) {
			return errors.New("Нет доступа")
		}

		var items []models.Comment
		if err := q.Preload("CreatedBy").Where("task_id = ?", taskID).
			Order("created_at ASC").Find(&items).Error; err != nil {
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
		if !models.HasTaskAccess(c.DB, item.TaskID, uid) {
			return errors.New("Нет доступа")
		}

		item.CreatedByID = &uid

		if err := c.DB.Create(item).Error; err != nil {
			return err
		}

		if err := c.DB.Preload("CreatedBy").Preload("Task").First(item, "id = ?", item.ID).Error; err != nil {
			return err
		}

		ctx.JSON(http.StatusCreated, item)

		to := []uuid.UUID{}
		if item.Task.CreatedByID != nil {
			to = append(to, *item.Task.CreatedByID)
		}
		if item.Task.ExecutorID != nil {
			to = append(to, *item.Task.ExecutorID)
		}
		c.Hub.SendTo(uid, "comment_created", item, to...)

		return nil
	}))

	return c
}
