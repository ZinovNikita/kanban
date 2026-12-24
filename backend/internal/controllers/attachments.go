package controllers

import (
	"backend/internal/models"
	"backend/internal/ws"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"gorm.io/gorm"
)

type AttachmentController struct {
	BaseController[models.Attachment]
	Minio  *minio.Client
	Bucket string
}

func NewAttachmentController(rgroup *gin.RouterGroup, db *gorm.DB, hub *ws.Hub) *AttachmentController {
	minioClient, err := minio.New(os.Getenv("S3_ENDPOINT"), &minio.Options{
		Creds: credentials.NewStaticV4(
			os.Getenv("MINIO_ROOT_USER"),
			os.Getenv("MINIO_ROOT_PASSWORD"),
			"",
		),
		Secure: os.Getenv("S3_SECURE") == "Yes",
	})

	if err != nil {
		panic("Minio не подключается: " + err.Error())
	}

	bucket := os.Getenv("S3_BUCKET")
	ctx := context.Background()

	exists, err := minioClient.BucketExists(ctx, bucket)
	if err != nil || !exists {
		err = minioClient.MakeBucket(ctx, bucket, minio.MakeBucketOptions{})
		if err != nil {
			panic(err.Error())
		}
	}

	c := &AttachmentController{
		BaseController: BaseController[models.Attachment]{
			DB:  db,
			Hub: hub,
		},
		Minio:  minioClient,
		Bucket: bucket,
	}

	var attachableModels = map[string]any{
		"Task": &models.Task{},
	}

	rgroup.GET("/download/:attId", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		attID, err := uuid.Parse(ctx.Param("attId"))
		if err != nil {
			return err
		}

		var att models.Attachment
		if err := c.DB.Where("id = ?", attID).First(&att).Error; err != nil {
			return err
		}

		switch att.ModelName {
		case "Task":
			if !models.HasTaskAccess(c.DB, att.EntityID, uid) {
				return errors.New("Нет доступа")
			}
		// Можно добавить файлы например в Комментарии или другие сущности
		default:
			return errors.New("модель " + att.ModelName + " не поддерживает вложения")
		}

		obj, err := c.Minio.GetObject(
			ctx.Request.Context(),
			c.Bucket,
			att.StorageKey,
			minio.GetObjectOptions{})

		if err != nil {
			return err
		}
		defer obj.Close()

		stat, err := obj.Stat()
		if err != nil {
			return errors.New("файл не найден в хранилище")
		}

		fileName := url.PathEscape(att.FileName)
		ctx.Writer.Header().Set("Content-Type", att.MimeType)
		ctx.Writer.Header().Set("Content-Length", strconv.FormatInt(stat.Size, 10))
		ctx.Writer.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename*=UTF-8''%s`, fileName))

		if _, err := io.Copy(ctx.Writer, obj); err != nil {
			return err
		}
		return nil
	}))

	rgroup.GET("/:model/:id", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		modelName := ctx.Param("model")
		if _, ok := attachableModels[modelName]; !ok {
			return errors.New("модель " + modelName + " не поддерживает вложения")
		}

		entityID, err := uuid.Parse(ctx.Param("id"))
		if err != nil {
			return err
		}

		switch modelName {
		case "Task":
			if !models.HasTaskAccess(c.DB, entityID, uid) {
				return errors.New("Нет доступа")
			}
		}

		if err := c.DB.Model(attachableModels[modelName]).
			Where("id = ?", entityID).First(&map[string]any{}).Error; err != nil {
			return err
		}

		var atts []models.Attachment
		if err := c.DB.Where("model_name = ? AND entity_id = ?", modelName, entityID).
			Order("created_at ASC").Find(&atts).Error; err != nil {
			return err
		}

		ctx.JSON(http.StatusOK, atts)
		return nil
	}))

	rgroup.POST("/:model/:id", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		modelName := ctx.Param("model")
		if _, ok := attachableModels[modelName]; !ok {
			return errors.New("модель " + modelName + " не поддерживает вложения")
		}

		entityID, err := uuid.Parse(ctx.Param("id"))
		if err != nil {
			return err
		}

		switch modelName {
		case "Task":
			if !models.HasTaskAccess(c.DB, entityID, uid) {
				return errors.New("Нет доступа")
			}
		}

		if err := c.DB.Model(attachableModels[modelName]).
			Where("id = ?", entityID).First(&map[string]any{}).Error; err != nil {
			return err
		}

		fileHeader, err := ctx.FormFile("file")
		if err != nil {
			return err
		}
		if fileHeader.Size > 10<<20 {
			return errors.New("файл больше 10 МБ")
		}

		f, err := fileHeader.Open()
		if err != nil {
			return err
		}
		defer f.Close()

		key := uuid.New().String() + filepath.Ext(fileHeader.Filename)

		mime := fileHeader.Header.Get("Content-Type")
		if mime == "" {
			mime = "application/octet-stream"
		}

		if _, err := c.Minio.PutObject(ctx.Request.Context(), c.Bucket, key, f, fileHeader.Size,
			minio.PutObjectOptions{ContentType: mime}); err != nil {
			return err
		}

		att := models.Attachment{
			ModelName:  modelName,
			EntityID:   entityID,
			FileName:   fileHeader.Filename,
			StorageKey: key,
			MimeType:   mime,
			Size:       fileHeader.Size,
		}
		if err := c.DB.Create(&att).Error; err != nil {
			return err
		}

		ctx.JSON(http.StatusCreated, att)
		return nil
	}))

	rgroup.DELETE("/remove/:attId", c.AddHandler(func(ctx *gin.Context, uid uuid.UUID) error {
		attID, err := uuid.Parse(ctx.Param("attId"))
		if err != nil {
			return err
		}

		var att models.Attachment
		if err := c.DB.Where("id = ?", attID).First(&att).Error; err != nil {
			return err
		}

		switch att.ModelName {
		case "Task":
			if !models.HasTaskAccess(c.DB, att.EntityID, uid) {
				return errors.New("Нет доступа")
			}
		default:
			return errors.New("модель " + att.ModelName + " не поддерживает вложения")
		}

		if err := c.Minio.RemoveObject(ctx.Request.Context(), c.Bucket, att.StorageKey, minio.RemoveObjectOptions{}); err != nil {
			return err
		}

		if err := c.DB.Delete(&att).Error; err != nil {
			return err
		}

		ctx.Status(http.StatusNoContent)
		return nil
	}))

	return c
}
