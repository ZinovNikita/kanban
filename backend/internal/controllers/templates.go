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

type TemplateController struct {
	BaseController[models.Template]
}

func NewTemplateController(rgroup *gin.RouterGroup, db *gorm.DB, hub *ws.Hub) *TemplateController {
	c := &TemplateController{
		BaseController: BaseController[models.Template]{
			DB:  db,
			Hub: hub,
		},
	}

	rgroup.GET("", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		q := c.DB.Model(new(models.Template))
		var items []models.Template
		if err := q.Where("created_by_id = ?", uid).Find(&items).Error; err != nil {
			return err
		}

		ctx.JSON(http.StatusOK, gin.H{
			"items": items,
		})
		return nil
	}))

	rgroup.POST("", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		item := new(models.Template)
		if err := ctx.ShouldBindJSON(item); err != nil {
			return err
		}

		item.CreatedByID = &uid

		if err := c.DB.Create(item).Error; err != nil {
			return err
		}

		ctx.JSON(http.StatusCreated, gin.H{
			"created": true,
		})
		return nil
	}))

	rgroup.POST("/:id/view", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		tmpID, err := uuid.Parse(ctx.Param("id"))
		if err != nil {
			return err
		}

		var tmp models.Template
		if err := c.DB.First(&tmp, "created_by_id = ? AND id = ?", uid, tmpID).Error; err != nil {
			return errors.New("запись не найдена")
		}

		err = c.DB.Transaction(func(tx *gorm.DB) error {
			view := new(models.View)
			view.Name = tmp.Name
			view.CreatedByID = &uid
			if err := c.DB.Create(view).Error; err != nil {
				return err
			}
			err := c.AuditWrite(view.ID, uid, view.ModelName(), "Создание по шаблону "+tmp.Name)
			if err != nil {
				return err
			}
			for _, g := range tmp.Groups {
				group := new(models.Group)
				group.CreatedByID = &uid
				group.ViewID = view.ID
				group.Name = g
				if err := c.DB.Create(group).Error; err != nil {
					return err
				}
				err := c.AuditWrite(group.ID, uid, group.ModelName(), "Создание по шаблону "+tmp.Name)
				if err != nil {
					return err
				}
			}
			ctx.JSON(http.StatusCreated, view)
			return nil
		})

		if err != nil {
			return err
		}

		return nil
	}))

	rgroup.DELETE("/:id", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		var item models.Template
		if err := c.DB.First(&item, "id = ?", ctx.Param("id")).Error; err != nil {
			return errors.New("запись не найдена")
		}

		item.UpdatedByID = &uid

		result := c.DB.Delete(new(models.Template), "id = ?", ctx.Param("id"))
		if result.Error != nil {
			return result.Error
		}

		ctx.JSON(http.StatusOK, gin.H{"deleted": true})

		return nil
	}))

	return c
}
