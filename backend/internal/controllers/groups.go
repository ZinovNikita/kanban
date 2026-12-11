package controllers

import (
	"backend/internal/models"
	"backend/internal/ws"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type GroupController struct {
	BaseController[models.Group]
}

func NewGroupController(rgroup *gin.RouterGroup, db *gorm.DB, hub *ws.Hub) *GroupController {
	c := &GroupController{
		BaseController: BaseController[models.Group]{
			DB:  db,
			Hub: hub,
		},
	}

	c.Seed(func() error {
		inbox := models.Group{
			BaseModel: models.BaseModel{
				ID:          models.InboxGroupID,
				CreatedByID: &models.UserAdminID,
			},
			ViewID: models.InboxViewID,
			Name:   "Мусорка",
		}
		return c.DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&inbox).Error
	})

	rgroup.GET("", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		q := c.DB.Model(new(models.Group))
		view_id := ctx.Query("view_id")
		if len(view_id) > 0 {
			q = q.Where("view_id = ?", view_id)
		}

		var items []models.Group
		if err := q.Find(&items).Error; err != nil {
			return err
		}

		ctx.JSON(http.StatusOK, gin.H{
			"items": items,
		})
		return nil
	}))

	rgroup.GET("/:id", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		var item models.Group
		if err := c.DB.First(&item, "id = ?", ctx.Param("id")).Error; err != nil {
			return errors.New("запись не найдена")
		}
		ctx.JSON(http.StatusOK, item)
		return nil
	}))

	rgroup.POST("", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		item := new(models.Group)
		if err := ctx.ShouldBindJSON(item); err != nil {
			return err
		}

		var view models.View
		if err := db.First(&view, "id = ?", item.ViewID).Error; err != nil {
			return errors.New("доска не найдена")
		}

		if view.CreatedByID == nil || *view.CreatedByID != uid {
			return errors.New("нет доступа к этой доске")
		}

		var maxPos int
		db.Model(&models.View{}).Where("view_id = ?", item.ViewID).Select("COALESCE(MAX(position), -1)").Scan(&maxPos)
		item.Position = maxPos + 1
		item.CreatedByID = &uid

		if err := c.DB.Create(item).Error; err != nil {
			return err
		}

		ctx.JSON(http.StatusCreated, item)

		return c.AuditWrite(item.ID, uid, item.ModelName(), "Создание")
	}))

	rgroup.PUT("/:id", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		var item models.Group
		if err := c.DB.First(&item, "id = ?", ctx.Param("id")).Error; err != nil {
			return err
		}

		if item.ID == models.InboxGroupID {
			return errors.New("Мусорку изменить нельзя")
		}

		patch := new(models.Group)
		if err := ctx.ShouldBindJSON(patch); err != nil {
			return err
		}

		item.UpdatedByID = &uid

		if err := c.DB.Model(&item).Updates(patch).Error; err != nil {
			return err
		}

		ctx.JSON(http.StatusOK, item)

		return c.AuditWrite(item.ID, uid, item.ModelName(), "Изменение")
	}))

	rgroup.DELETE("/:id", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		var item models.Group
		if err := c.DB.First(&item, "id = ?", ctx.Param("id")).Error; err != nil {
			return errors.New("запись не найдена")
		}

		if item.ID == models.InboxGroupID {
			return errors.New("Мусорку удалить нельзя")
		}

		item.UpdatedByID = &uid

		result := c.DB.Delete(new(models.Group), "id = ?", ctx.Param("id"))
		if result.Error != nil {
			return result.Error
		}

		ctx.JSON(http.StatusOK, gin.H{"deleted": true})

		return c.AuditWrite(item.ID, uid, item.ModelName(), "Удаление")
	}))

	return c
}
