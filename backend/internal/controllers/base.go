package controllers

import (
	"net/http"
	"time"
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"backend/internal/models"
)

const (
	sessionCookieName = "session_token"
	sessionTTL        = 7 * 24 * time.Hour
)

type FilterRule struct {
	Column string
	Op     string
}

type BaseController[T any] struct {
	DB *gorm.DB
	BeforeCreate func(c *gin.Context, item *T) error
	BeforeUpdate func(c *gin.Context, item T, patch *T) error
	BeforeDelete func(c *gin.Context, item T) error
	ListFilter 	 map[string]FilterRule
}

type ControllerHandler[T any] func(c *gin.Context, uid uuid.UUID) error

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

func (b *BaseController[T]) AuditWrite(eid, uid uuid.UUID, act string) error {
	audit := new(models.Audit)
	audit.Action = act
	audit.EntityID = item.ID
	audit.CreatedByID = &uid

	if err := b.DB.Create(audit).Error; err != nil {
		return err
	}
	return nil
}

