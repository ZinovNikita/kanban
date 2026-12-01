package controllers

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"backend/internal/models"
)

type GroupController struct {
	BaseController[models.Group]
}

func NewGroupController(rgroup *gin.RouterGroup, db *gorm.DB) *GroupController {
	c := &GroupController{
		BaseController: *NewController[models.Group](db),
	}

	c.RegisterRoutes(rgroup)

	return c
}
