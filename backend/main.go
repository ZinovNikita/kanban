package main

import (
	"backend/internal/controllers"
	"backend/internal/database"
	"backend/internal/models"
	"backend/internal/ws"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	db := database.Connect()
	err := db.AutoMigrate(
		&models.Audit{},
		&models.User{},
		&models.Session{},
		&models.View{},
		&models.Access{},
		&models.Group{},
		&models.Task{},
		&models.Comment{},
		&models.Attachment{},
		&models.Template{},
	)
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_tasks_tags ON tasks USING GIN ((select jsonb_array_elements_text(tags)))`)

	if err != nil {
		panic("миграция не прошла: " + err.Error())
	}
	r := gin.Default()

	hub := ws.NewHub()

	r.GET("/ws", func(ctx *gin.Context) {
		hub.HandleConnect(ctx, db)
	})

	api := r.Group("/api")
	controllers.NewAuditController(api.Group("/audit"), db, hub)
	controllers.NewUserController(api.Group("/users"), db, hub)
	controllers.NewViewController(api.Group("/views"), db, hub)
	controllers.NewGroupController(api.Group("/groups"), db, hub)
	controllers.NewTaskController(api.Group("/tasks"), db, hub)
	controllers.NewAccessController(api.Group("/access"), db, hub)
	controllers.NewCommentController(api.Group("/comments"), db, hub)
	controllers.NewAttachmentController(api.Group("/attachments"), db, hub)
	controllers.NewTemplateController(api.Group("/templates"), db, hub)

	port := os.Getenv("PORT")
	r.Run(":" + port)
}
