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

type TaskController struct {
	BaseController[models.Task]
}

func NewTaskController(rgroup *gin.RouterGroup, db *gorm.DB, hub *ws.Hub) *TaskController {
	c := &TaskController{
		BaseController: BaseController[models.Task]{
			DB:  db,
			Hub: hub,
		},
	}

	rgroup.GET("/search", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		q := c.DB.Model(new(models.Task))
		name := ctx.Query("q")
		if len(name) == 0 {
			return errors.New("Не верный запрос")
		}

		var items []models.Task
		if err := q.Scopes(models.AccessibleTasks(uid)).
			Preload("Group").Preload("Group.View").
			Where("tasks.title ilike '%'||?||'%' OR tasks.description ilike '%'||?||'%'", name, name).
			Limit(20).Order("tasks.position ASC").Find(&items).Error; err != nil {
			return err
		}

		ctx.JSON(http.StatusOK, gin.H{
			"items": items,
		})
		return nil
	}))

	rgroup.GET("", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		q := c.DB.Model(new(models.Task))
		groupID, err := uuid.Parse(ctx.Query("group_id"))
		if err != nil {
			return err
		}

		var items []models.Task
		if err := q.Scopes(models.AccessibleTasks(uid)).
			Preload("Executor").Preload("Group").Where("tasks.group_id = ?", groupID).
			Order("tasks.position ASC").Find(&items).Error; err != nil {
			return err
		}

		ctx.JSON(http.StatusOK, gin.H{
			"items": items,
		})
		return nil
	}))

	rgroup.GET("/:id", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		taskID, err := uuid.Parse(ctx.Param("id"))
		if err != nil {
			return err
		}
		var item models.Task

		if err := c.DB.Scopes(models.AccessibleTasks(uid)).First(&item, "tasks.id = ?", taskID).Error; err != nil {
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

		group := new(models.Group)
		if err := c.DB.Scopes(models.AccessibleGroups(uid)).
			First(&group, "groups.id = ?", item.GroupID).Error; err != nil {
			return err
		}

		var maxPos *float64
		pos := 1000.0
		err := c.DB.Model(new(models.Task)).Select("MAX(position)").
			Where("group_id = ?", item.GroupID).Scan(&maxPos).Error
		if err == nil && maxPos != nil {
			pos = *maxPos + 1000
		}

		item.CreatedByID = &uid
		item.Position = pos

		if err := c.DB.Create(item).Error; err != nil {
			return err
		}

		ctx.JSON(http.StatusCreated, item)

		return c.AuditWrite(item.ID, uid, item.ModelName(), "Создание")
	}))

	rgroup.PUT("/:id", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		taskID, err := uuid.Parse(ctx.Param("id"))
		if err != nil {
			return err
		}

		var item models.Task
		if err := c.DB.Scopes(models.AccessibleTasks(uid)).First(&item, "tasks.id = ?", taskID).Error; err != nil {
			return err
		}

		patch := new(models.Task)
		if err := ctx.ShouldBindJSON(patch); err != nil {
			return err
		}

		item.UpdatedByID = &uid

		if err := c.DB.Model(&item).Select("title", "description", "executor_id", "deadline", "tags", "checklist").
			Updates(patch).Error; err != nil {
			return err
		}

		ctx.JSON(http.StatusOK, item)

		return c.AuditWrite(item.ID, uid, item.ModelName(), "Изменение")
	}))

	rgroup.PATCH("/:id/move", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		var item, newItem models.Task
		var req struct {
			GroupID uuid.UUID `json:"group_id"`
			PrevID  *string   `json:"prev_id"`
			NextID  *string   `json:"next_id"`
		}
		if err := ctx.ShouldBindJSON(&req); err != nil {
			return err
		}

		taskID, err := uuid.Parse(ctx.Param("id"))
		if err != nil {
			return err
		}

		if err := c.DB.Scopes(models.AccessibleTasks(uid)).
			Preload("Group").First(&item, "tasks.id = ?", taskID).Error; err != nil {
			return err
		}

		if req.GroupID != models.InboxGroupID {
			var newGroup models.Group
			if err := c.DB.Scopes(models.AccessibleGroups(uid)).
				First(&newGroup, "groups.id = ?", req.GroupID).Error; err != nil {
				return err
			}

			if item.Group.ViewID != models.InboxViewID && item.Group.ViewID != newGroup.ViewID {
				return errors.New("Запрещен перенос в другую доску")
			}
		}

		err = c.DB.Transaction(func(tx *gorm.DB) error {
			var pos float64
			var prev, next models.Task

			switch {
			case req.PrevID != nil && req.NextID != nil:
				if err := tx.Select("position").Where("group_id = ? AND id = ?", req.GroupID, *req.PrevID).First(&prev).Error; err != nil {
					return err
				}
				if err := tx.Select("position").Where("group_id = ? AND id = ?", req.GroupID, *req.NextID).First(&next).Error; err != nil {
					return err
				}
				pos = (prev.Position + next.Position) / 2
				if next.Position-prev.Position < 0.001 {
					if err := models.ReindexGroup(tx, req.GroupID); err != nil {
						return err
					}
					if err := tx.Select("position").Where("group_id = ? AND id = ?", req.GroupID, *req.PrevID).First(&prev).Error; err != nil {
						return err
					}
					if err := tx.Select("position").Where("group_id = ? AND id = ?", req.GroupID, *req.NextID).First(&next).Error; err != nil {
						return err
					}
					pos = (prev.Position + next.Position) / 2
				}
			case req.PrevID != nil:
				if err := tx.Select("position").Where("group_id = ? AND id = ?", req.GroupID, *req.PrevID).First(&prev).Error; err != nil {
					return err
				}
				pos = prev.Position + 1000
			case req.NextID != nil:
				if err := tx.Select("position").Where("group_id = ? AND id = ?", req.GroupID, *req.NextID).First(&next).Error; err != nil {
					return err
				}
				pos = next.Position - 1000
			default:
				pos = 1000
			}

			return tx.Model(&models.Task{}).
				Where("id = ?", taskID).
				Updates(map[string]any{"group_id": req.GroupID, "position": pos}).Error
		})

		if err != nil {
			return err
		}

		if err := c.DB.Preload("Group").Where("id = ?", taskID).First(&newItem).Error; err != nil {
			return err
		}

		viewUsers, err := models.GetViewUsers(c.DB, newItem.Group.ViewID)

		if err != nil {
			return err
		}
		ctx.JSON(http.StatusOK, gin.H{"moved": true})

		c.Hub.SendTo(uid, "task_moved", map[string]any{
			"task_id":       item.ID,
			"from_group_id": item.GroupID,
			"to_group_id":   newItem.GroupID,
			"from_view_id":  item.Group.ViewID,
			"to_view_id":    newItem.Group.ViewID,
			"message":       "Карточка перемещена",
		}, viewUsers...)

		return c.AuditWrite(taskID, uid, item.ModelName(), "Перемещение")
	}))

	rgroup.DELETE("/:id", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		var item models.Task
		if err := c.DB.Scopes(models.AccessibleTasks(uid)).First(&item, "tasks.id = ?", ctx.Param("id")).Error; err != nil {
			return errors.New("запись не найдена")
		}

		result := c.DB.Delete(new(models.Task), "id = ?", ctx.Param("id"))
		if result.Error != nil {
			return result.Error
		}

		ctx.JSON(http.StatusOK, gin.H{"deleted": true})

		return c.AuditWrite(item.ID, uid, item.ModelName(), "Удаление")
	}))
	return c
}
