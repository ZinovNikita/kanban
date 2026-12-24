package ws

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"gorm.io/gorm"

	"backend/internal/auth"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		allowed := []string{os.Getenv("MINIO_ROOT_ALLOWED")}
		for _, o := range allowed {
			if r.Header.Get("Origin") == o {
				return true
			}
		}
		return false
	},
}

func (h *Hub) HandleConnect(ctx *gin.Context, db *gorm.DB) {
	uid, err := auth.CheckSession(ctx, db)
	if err != nil {
		ctx.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	conn, err := upgrader.Upgrade(ctx.Writer, ctx.Request, nil)
	if err != nil {
		log.Println("ws upgrade:", err)
		return
	}

	s := &connState{conn: conn, uid: uid}
	h.add(s)

	// соединение живёт, пока жив read-loop: от клиента сервер ничего не читает,
	// но разрыв (закрыли вкладку, умер SW) ловится здесь
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			h.remove(s)
			return
		}
	}
}
