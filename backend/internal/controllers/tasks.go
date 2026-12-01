package controllers

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"backend/internal/models"
)

type TaskController struct {
	BaseController[models.Task]
}

func NewTaskController(rgroup *gin.RouterGroup, db *gorm.DB) *TaskController {
	c := &TaskController{
		BaseController: *NewController[models.Task](db),
	}

	c.ListFilter = map[string]controllers.FilterRule{
		"group_id": {Column: "tasks.group_id", Op: controllers.OpEq},
	}

	c.RegisterRoutes(rgroup)

	rgroup.GET("/:id/stats", c.Stats)
	return c
}

func (pc *TaskController) Stats(c *gin.Context) {
	var count int64
	if err := pc.DB.Model(&models.Task{}).Count(&count).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"total": count})
}
