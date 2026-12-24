package ws

import (
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"gorm.io/gorm"

	"backend/internal/auth"
)

const (
	pingInterval = 30 * time.Second
	pongTimeout  = 10 * time.Second
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		allowed := strings.Split(os.Getenv("WS_ALLOWED_ORIGIN"), ",")
		if len(allowed) == 0 || allowed[0] == "" {
			return false
		}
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
	defer h.remove(s)

	// клиент обязан отвечать на ping; не ответил — соединение мёртвое
	conn.SetReadDeadline(time.Now().Add(pongTimeout + pingInterval))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(pongTimeout))
	})

	stop := make(chan struct{})
	defer close(stop)

	go func() {
		ticker := time.NewTicker(pingInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				if err := s.ping(); err != nil {
					h.remove(s)
					return
				}
			case <-stop:
				return
			}
		}
	}()

	// разрыв ловится в read-loop: закрыли вкладку, умер SW и т. д.
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			return
		}
	}
}
