package routes

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/raweego/backend/internal/api/response"
	"github.com/raweego/backend/internal/usecase"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 512
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		// In production, restrict to allowed origins
		return true
	},
}

// SetupWebSocketRoute registers the WebSocket endpoint
func SetupWebSocketRoute(api *gin.RouterGroup, notifSvc *usecase.NotificationService) {
	// Must be placed under a protected route group where SupabaseAuth is applied
	api.GET("/notifications/ws", func(c *gin.Context) {
		serveWs(c.Writer, c.Request, c, notifSvc)
	})
}

// serveWs handles websocket requests from the peer.
func serveWs(w http.ResponseWriter, r *http.Request, c *gin.Context, notifSvc *usecase.NotificationService) {
	// Extract user ID from gin context (set by SupabaseAuth middleware)
	userIDStr, exists := c.Get("user_id")
	if !exists {
		log.Println("WS: No user_id in context")
		c.JSON(http.StatusUnauthorized, gin.H{"error": response.ErrUnauthorized})
		return
	}

	userID, err := uuid.Parse(userIDStr.(string))
	if err != nil {
		log.Printf("WS: Invalid user_id format: %v", err)
		c.JSON(http.StatusUnauthorized, gin.H{"error": response.ErrInvalidUserID})
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WS: Upgrade failed: %v", err)
		return
	}

	// Register connection with NotificationService
	notifSvc.AddConnection(userID, conn)

	// Clean up on disconnect
	defer func() {
		notifSvc.RemoveConnection(userID, conn)
		conn.Close()
	}()

	conn.SetReadLimit(maxMessageSize)
	conn.SetReadDeadline(time.Now().Add(pongWait))
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	// Start ping ticker to keep connection alive
	ticker := time.NewTicker(pingPeriod)
	defer ticker.Stop()

	// Handle outgoing pings concurrently
	go func() {
		for {
			select {
			case <-ticker.C:
				conn.SetWriteDeadline(time.Now().Add(writeWait))
				if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
					return
				}
			}
		}
	}()

	// Read loop (for bidirectional chat/acknowledgements)
	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WS: unexpected close error: %v", err)
			}
			break
		}
		
		// Future: Handle incoming chat messages, AI query triggers, or delivery ACKs
		log.Printf("WS: Received message from user %s: %s", userID, message)
	}
}
