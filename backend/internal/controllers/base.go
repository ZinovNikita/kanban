package controllers

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"backend/internal/models"
)

const (
	sessionCookieName = "session_token"
	sessionTTL        = 7 * 24 * time.Hour
)

type BaseController[T any] struct {
	DB           *gorm.DB
	BeforeCreate func(c *gin.Context, item *T) error
	BeforeUpdate func(c *gin.Context, item T, patch *T) error
	BeforeDelete func(c *gin.Context, item T) error
}

type ControllerHandler[T any] func(c *gin.Context, uid uuid.UUID) error
type ControllerSeed[T any] func() error

func (b *BaseController[T]) CurrentUserID(c *gin.Context) (uuid.UUID, error) {
	raw, err := c.Cookie(sessionCookieName)
	if err != nil || raw == "" {
		return uuid.Nil, err
	}

	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, err
	}

	var session models.Session
	if err := b.DB.First(&session, "id = ? AND expires_at > ?", id, time.Now()).Error; err != nil {
		return uuid.Nil, err
	}
	return session.UserID, nil
}

func (b *BaseController[T]) AddHandler(fn ControllerHandler[T]) gin.HandlerFunc {
	return func(c *gin.Context) {
		uid, err := b.CurrentUserID(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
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

func (b *BaseController[T]) AuditWrite(eid, uid uuid.UUID, mname, act string) error {
	audit := new(models.Audit)
	audit.Action = act
	audit.EntityID = eid
	audit.ModelName = mname
	audit.CreatedByID = &uid

	if err := b.DB.Create(audit).Error; err != nil {
		return err
	}
	return nil
}
