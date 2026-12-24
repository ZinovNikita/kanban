package controllers

import (
	"errors"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"backend/internal/auth"
	"backend/internal/models"
	"backend/internal/ws"
)

type UserController struct {
	BaseController[models.User]
}

func NewUserController(rgroup *gin.RouterGroup, db *gorm.DB, hub *ws.Hub) *UserController {
	c := &UserController{
		BaseController: BaseController[models.User]{
			DB:  db,
			Hub: hub,
		},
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
		uid, err := auth.CheckSession(ctx, c.DB)
		if err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "не авторизован"})
			return
		}

		var user models.User
		if err := c.DB.First(&user, "id = ?", uid).Error; err != nil {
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
		if len(name) == 0 {
			return errors.New("Не верный запрос")
		}

		q = q

		var items []models.User
		if err := q.Where("name ilike '%'||?||'%' OR email ilike '%'||?||'%'", name, name).
			Limit(20).Order("name ASC").Find(&items).Error; err != nil {
			return err
		}

		ctx.JSON(http.StatusOK, gin.H{
			"items": items,
		})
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

		c.AuditWrite(user.ID, user.ID, user.ModelName(), "Регистрация")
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
			ExpiresAt: time.Now().Add(SessionTTL),
		}

		err := c.DB.Create(&session).Error
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.AuditWrite(user.ID, user.ID, user.ModelName(), "Вход")

		ctx.SetCookie(auth.SessionCookieName, session.ID.String(), int(SessionTTL.Seconds()), "/", "", false, true)

		ctx.JSON(http.StatusOK, gin.H{"user": user})
	})

	rgroup.POST("/logout", func(ctx *gin.Context) {
		raw, _ := ctx.Cookie(auth.SessionCookieName)
		if raw != "" {
			if id, err := uuid.Parse(raw); err == nil {
				c.DB.Delete(&models.Session{}, "id = ?", id)
				c.AuditWrite(id, id, "User", "Выход")
			}
		}

		ctx.SetCookie(auth.SessionCookieName, "", -1, "/", "", false, true)
		ctx.JSON(http.StatusOK, gin.H{"logged_out": true})
	})
	return c
}
