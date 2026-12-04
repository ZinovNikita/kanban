package controllers

import (
	"net/http"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"backend/internal/models"
)

type CommentController struct {
	BaseController[models.Comment]
}

func NewCommentController(rgroup *gin.RouterGroup, db *gorm.DB) *CommentController {
	c := &CommentController{
		BaseController: BaseController[models.Comment]{DB: db},
	}

	rgroup.GET("", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		fmt.Println(">>> COMMENTS HANDLER HIT2")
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
		
		for _, it := range items {
			if it.CreatedBy != nil {
				fmt.Printf(">>> CreatedBy loaded: %+v\n", it.CreatedBy)
			} else {
				fmt.Println(">>> CreatedBy is NIL")
			}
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

		ctx.JSON(http.StatusCreated, item)
		return nil
	}))

	return c
}
