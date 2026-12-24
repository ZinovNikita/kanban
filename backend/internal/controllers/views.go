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

type ViewController struct {
	BaseController[models.View]
}

func NewViewController(rgroup *gin.RouterGroup, db *gorm.DB, hub *ws.Hub) *ViewController {
	c := &ViewController{
		BaseController: BaseController[models.View]{
			DB:  db,
			Hub: hub,
		},
	}

	c.Seed(func() error {
		inbox := models.View{
			BaseModel: models.BaseModel{
				ID:          models.InboxViewID,
				CreatedByID: &models.UserAdminID,
			},
			Name: "Мусорка",
		}
		return c.DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&inbox).Error
	})

	rgroup.GET("", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		q := c.DB.Model(new(models.View))
		name := ctx.Query("name")
		if len(name) > 0 {
			q = q.Where("name ilike '%'||?||'%'", name)
		}

		var items []models.View
		if err := q.Scopes(models.AccessibleViews(uid)).Where("views.created_by_id = ?", uid).
			Order("views.created_at ASC").Find(&items).Error; err != nil {
			return err
		}

		ctx.JSON(http.StatusOK, gin.H{
			"items": items,
		})
		return nil
	}))

	rgroup.GET("/:id", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		viewID, err := uuid.Parse(ctx.Param("id"))
		if err != nil {
			return err
		}

		var item models.View
		if err := c.DB.Scopes(models.AccessibleViews(uid)).First(&item, "views.id = ?", viewID).Error; err != nil {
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

		return c.AuditWrite(item.ID, uid, item.ModelName(), "Создание")
	}))

	rgroup.PUT("/:id", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		viewID, err := uuid.Parse(ctx.Param("id"))
		if err != nil {
			return err
		}

		var item models.View
		if err := c.DB.Scopes(models.AccessibleViews(uid)).
			First(&item, "views.created_by_id = ? AND views.id = ?", uid, viewID).Error; err != nil {
			return errors.New("запись не найдена")
		}

		if item.ID == models.InboxViewID {
			return errors.New("Мусорку изменить нельзя")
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

		return c.AuditWrite(item.ID, uid, item.ModelName(), "Изменение")
	}))

	rgroup.DELETE("/:id", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		viewID, err := uuid.Parse(ctx.Param("id"))
		if err != nil {
			return err
		}

		var item models.View
		if err := c.DB.Scopes(models.AccessibleViews(uid)).
			First(&item, "views.created_by_id = ? AND views.id = ?", uid, viewID).Error; err != nil {
			return errors.New("запись не найдена")
		}

		if item.ID == models.InboxViewID {
			return errors.New("Мусорку удалить нельзя")
		}

		return c.DB.Transaction(func(db *gorm.DB) error {
			var groups []models.Group
			if err := db.Where("view_id = ?", item.ID).Find(&groups).Error; err != nil {
				return err
			}
			if err := db.Where("view_id = ?", item.ID).Delete(&models.Access{}).Error; err != nil {
				return err
			}
			for _, g := range groups {
				var tasks []models.Task
				if err := db.Where("group_id = ?", g.ID).Find(&tasks).Error; err != nil {
					return err
				}
				for _, t := range tasks {
					if err := db.Model(new(models.Task)).Where("id = ?", t.ID).Update("group_id", models.InboxGroupID).Error; err != nil {
						return err
					}
					if err := c.AuditWriteOn(db, t.ID, uid, t.ModelName(), "Перенос в Мусорку"); err != nil {
						return err
					}
				}
				if err := db.Delete(new(models.Group), "id = ?", g.ID).Error; err != nil {
					return err
				}
				if err := c.AuditWriteOn(db, g.ID, uid, g.ModelName(), "Удаление"); err != nil {
					return err
				}
			}
			if err := db.Delete(new(models.View), "id = ?", item.ID).Error; err != nil {
				return err
			}
			if err := c.AuditWriteOn(db, item.ID, uid, item.ModelName(), "Удаление"); err != nil {
				return err
			}
			ctx.JSON(http.StatusOK, gin.H{"deleted": true})
			return nil
		})
	}))

	return c
}
