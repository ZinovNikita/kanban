package controllers

import (
	"net/http"
	"strconv"
	"time"
	"reflect"
	"strings"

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

func NewController[T any](db *gorm.DB) *BaseController[T] {
	return &BaseController[T]{DB: db}
}

func (b *BaseController[T]) RegisterRoutes(group *gin.RouterGroup) {
	group.POST("", b.Create)
	group.GET("", b.List)
	group.GET("/:id", b.Get)
	group.PUT("/:id", b.Update)
	group.DELETE("/:id", b.Delete)
}

func addFilter(q *gorm.DB, rule FilterRule, value []string) *gorm.DB {
	switch rule.Op {
	case "<>":
		return q.Where(rule.Column+" <> ?", value[0])
	case "like":
		return q.Where(rule.Column+" LIKE ?", "%"+value[0]+"%")
	case ">=":
		return q.Where(rule.Column+" >= ?", value[0])
	case "<=":
		return q.Where(rule.Column+" <= ?", value[0])
	case ">":
		return q.Where(rule.Column+" > ?", value[0])
	case "<":
		return q.Where(rule.Column+" < ?", value[0])
	case "between":
		return q.Where(rule.Column+" between ? and ?", value[0], value[1])
	case "in":
		for i := range value {
			value[i] = strings.TrimSpace(value[i])
		}
		return q.Where(rule.Column+" IN ?", value)
	default:
		return q.Where(rule.Column+" = ?", value[0])
	}
}

func setFieldValue(item any, fieldName string, uid *uuid.UUID) bool {
	v := reflect.ValueOf(item)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return false
	}

	f := v.Elem().FieldByName(fieldName)
	if !f.IsValid() || !f.CanSet() {
		return false
	}

	switch f.Kind() {
	case reflect.Pointer: // поле вида *uuid.UUID (nullable)
		if f.IsNil() {
			f.Set(reflect.ValueOf(uid))
		}
	case reflect.Struct: // поле вида uuid.UUID
		if f.Type() == reflect.TypeOf(uuid.UUID{}) {
			f.Set(reflect.ValueOf(*uid))
		}
	default:
		return false
	}
	return true
}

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

func (b *BaseController[T]) List(c *gin.Context) {
	uid, err := b.CurrentUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 1
	}

	q := b.DB.Model(new(T))

	for param, rule := range b.ListFilter {
		value := c.QueryArray(param)
		if len(value) == 0 {
			continue
		}
		q = addFilter(q, rule, value)
	}

	var total int64
	countQ := q.Session(&gorm.Session{})
	if err := countQ.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var items []T
	if err := q.Limit(limit).Offset((page - 1) * limit).Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"meta": gin.H{
			"total": total,
			"page":  page,
			"limit": limit,
			"pages": (total + int64(limit) - 1) / int64(limit),
		},
	})
}

func (b *BaseController[T]) Get(c *gin.Context) {
	uid, err := b.CurrentUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	var item T
	if err := b.DB.First(&item, "id = ?", c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "запись не найдена"})
		return
	}

	c.JSON(http.StatusOK, item)
}

func (b *BaseController[T]) Create(c *gin.Context) {
	item := new(T)
	if err := c.ShouldBindJSON(item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if b.BeforeCreate != nil {
		if err := b.BeforeCreate(c, item); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}

	uid, err := b.CurrentUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	setFieldValue(item, "CreatedByID", &uid)

	if err := b.DB.Create(item).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, item)
}

func (b *BaseController[T]) Update(c *gin.Context) {
	var item T
	if err := b.DB.First(&item, "id = ?", c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "запись не найдена"})
		return
	}

	patch := new(T)
	if err := c.ShouldBindJSON(patch); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if b.BeforeUpdate != nil {
		if err := b.BeforeUpdate(c, item, patch); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}

	uid, err := b.CurrentUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	setFieldValue(item, "UpdatedByID", &uid)

	if err := b.DB.Model(&item).Updates(patch).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, item)
}

func (b *BaseController[T]) Delete(c *gin.Context) {
	var item T
	if err := b.DB.First(&item, "id = ?", c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "запись не найдена"})
		return
	}

	if b.BeforeDelete != nil {
		if err := b.BeforeDelete(c, item); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}

	uid, err := b.CurrentUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	setFieldValue(item, "UpdatedByID", &uid)

	result := b.DB.Delete(new(T), "id = ?", c.Param("id"))
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "запись не найдена"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"deleted": true})
}
