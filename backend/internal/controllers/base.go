package controllers

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"backend/internal/auth"
	"backend/internal/models"
	"backend/internal/ws"
)

type BaseController[T any] struct {
	DB  *gorm.DB
	Hub *ws.Hub
}

type ControllerHandler[T any] func(c *gin.Context, uid uuid.UUID) error
type ControllerSeed[T any] func() error

const (
	SessionTTL = 7 * 24 * time.Hour
)

func (b *BaseController[T]) AddHandler(fn ControllerHandler[T]) gin.HandlerFunc {
	return func(c *gin.Context) {
		uid, err := auth.CheckSession(c, b.DB)
		if err != nil {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		if err := fn(c, uid); err != nil {
			status := http.StatusInternalServerError
			if errors.Is(err, gorm.ErrRecordNotFound) {
				status = http.StatusNotFound
			}
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}
	}
}

func (b *BaseController[T]) Seed(fn ControllerSeed[T]) {
	if err := fn(); err != nil {
		panic("Seed не прошёл: " + err.Error())
	}
}

func (b *BaseController[T]) AuditWriteOn(db *gorm.DB, eid, uid uuid.UUID, mname, act string) error {
	audit := new(models.Audit)
	audit.Action = act
	audit.EntityID = eid
	audit.ModelName = mname
	audit.CreatedByID = &uid

	if err := db.Create(audit).Error; err != nil {
		return err
	}
	return nil
}
func (c *BaseController[T]) AuditWrite(entityID, userID uuid.UUID, entity, action string) error {
	return c.AuditWriteOn(c.DB, entityID, userID, entity, action)
}
