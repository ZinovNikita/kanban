package controllers

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"backend/internal/models"
)

type AccessController struct {
	BaseController[models.Access]
}

func NewAccessController(rgroup *gin.RouterGroup, db *gorm.DB) *AccessController {
	c := &AccessController{
		BaseController: *NewController[models.Access](db),
	}

	c.RegisterRoutes(rgroup)
	
	c.ListFilter = map[string]FilterRule{
		"view_id": {Column: "access.view_id", Op: "=="},
		"user_id": {Column: "access.user_id", Op: "=="},
	}

	return c
}

