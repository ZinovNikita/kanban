package controllers

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"backend/internal/models"
)

type ViewController struct {
	BaseController[models.View]
}

func NewViewController(rgroup *gin.RouterGroup, db *gorm.DB) *ViewController {
	c := &ViewController{
		BaseController: *NewController[models.View](db),
	}

	c.RegisterRoutes(rgroup)
	
	c.ListFilter = map[string]FilterRule{
		"name":     {Column: "views.name", Op: "like"},
		"created_by_id": {Column: "views.created_by_id", Op: "=="},
	}

	return c
}

