package controllers

import (
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"backend/internal/models"
)

type UserController struct {
	BaseController[models.User]
}

func NewUserController(rgroup *gin.RouterGroup, db *gorm.DB) *UserController {
	c := &UserController{
		BaseController: BaseController[models.User]{DB: db},
	}

	c.Seed(func() error {
		admin := models.User{
			ID:    models.UserAdminID,
			Name:  os.Getenv("ADMIN_NAME"),
			Email: os.Getenv("ADMIN_EMAIL"),
		}
		return c.DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&admin).Error
	})

	rgroup.GET("/me", func(ctx *gin.Context) {
		raw, err := ctx.Cookie(sessionCookieName)
		if err != nil || raw == "" {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "не авторизован"})
			return
		}
		id, err := uuid.Parse(raw)
		if err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "не авторизован"})
			return
		}

		var session models.Session
		if err := c.DB.First(&session, "id = ? AND expires_at > ?", id, time.Now()).Error; err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "сессия истекла"})
			return
		}

		var user models.User
		if err := c.DB.First(&user, "id = ?", session.UserID).Error; err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "не авторизован"})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"user":           user,
			"inbox_group_id": models.InboxGroupID,
			"inbox_view_id":  models.InboxViewID,
		})
	})

	rgroup.GET("/search", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		q := c.DB.Model(new(models.User))
		name := ctx.Query("q")
		q = q.Where("name ilike '%'||?||'%' OR email ilike '%'||?||'%'", name, name)

		var items []models.User
		if err := q.Find(&items).Error; err != nil {
			return err
		}

		ctx.JSON(http.StatusOK, gin.H{"items": items})
		return nil
	}))

	rgroup.POST("", func(ctx *gin.Context) {
		var req struct {
			Name     string `json:"name" binding:"required"`
			Email    string `json:"email" binding:"required,email"`
			Password string `json:"password" binding:"required"`
		}

		if err := ctx.ShouldBindJSON(&req); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		user := models.User{
			Name:     req.Name,
			Email:    req.Email,
			Password: string(hash),
		}

		if err := c.DB.Create(&user).Error; err != nil {
			ctx.JSON(http.StatusConflict, gin.H{"error": "логин или email уже заняты"})
			return
		}

		ctx.JSON(http.StatusCreated, gin.H{"user": user})

		err = c.AuditWrite(user.ID, user.ID, user.ModelName(), "Регистрация")
	})

	rgroup.POST("/login", func(ctx *gin.Context) {
		var req struct {
			Login    string `json:"login" binding:"required"` // username или email
			Password string `json:"password" binding:"required"`
		}
		if err := ctx.ShouldBindJSON(&req); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		var user models.User
		if err := c.DB.Where("name = ? OR email = ?", req.Login, req.Login).First(&user).Error; err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "неверный логин или пароль"})
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "неверный логин или пароль"})
			return
		}

		session := models.Session{
			UserID:    user.ID,
			ExpiresAt: time.Now().Add(sessionTTL),
		}

		err := c.DB.Create(&session).Error
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		err = c.AuditWrite(user.ID, user.ID, user.ModelName(), "Вход")

		ctx.SetCookie(sessionCookieName, session.ID.String(), int(sessionTTL.Seconds()), "/", "", false, true)

		ctx.JSON(http.StatusOK, gin.H{"user": user})
	})

	rgroup.POST("/logout", func(ctx *gin.Context) {
		raw, _ := ctx.Cookie(sessionCookieName)
		if raw != "" {
			id, err := uuid.Parse(raw)
			if err == nil {
				c.DB.Delete(&models.Session{}, "id = ?", id)
			}
			err = c.AuditWrite(id, id, "User", "Выход")
		}

		ctx.SetCookie(sessionCookieName, "", -1, "/", "", false, true)
		ctx.JSON(http.StatusOK, gin.H{"logged_out": true})
	})
	return c
}
