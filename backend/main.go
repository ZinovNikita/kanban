package main

import (
	"os"
	"github.com/gin-gonic/gin"
	"backend/internal/database"
	"backend/internal/controllers"
	"backend/internal/models"
	"backend/internal/ws"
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
	)
	if err != nil {
		panic("миграция не прошла: " + err.Error())
	}

	r := gin.Default()
	api := r.Group("/api")
	controllers.NewUserController(api.Group("/users"), db)
	controllers.NewViewController(api.Group("/views"), db)
	controllers.NewGroupController(api.Group("/groups"), db)
	controllers.NewTaskController(api.Group("/tasks"), db)
	controllers.NewAccessController(api.Group("/access"), db)
	controllers.NewCommentController(api.Group("/comments"), db)

	hub := ws.NewHub()
	r.GET("/ws", hub.HandleConnect)

	port := os.Getenv("PORT")
	r.Run(":" + port)
}
