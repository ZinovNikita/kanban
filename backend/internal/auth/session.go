package auth

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"backend/internal/models"
)

const (
	SessionCookieName = "session_token"
)

func CheckSession(ctx *gin.Context, db *gorm.DB) (uuid.UUID, error) {
	sessionID, err := ctx.Cookie(SessionCookieName)
	if err != nil || sessionID == "" {
		return uuid.Nil, errors.New("нет сессии")
	}

	var session models.Session
	if err := db.First(&session, "id = ?", sessionID).Error; err != nil {
		return uuid.Nil, errors.New("сессия не найдена")
	}

	if session.IsExpired() {
		db.Delete(&session, "id = ?", sessionID)
		return uuid.Nil, errors.New("сессия истекла")
	}

	return session.UserID, nil
}
