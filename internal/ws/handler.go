package ws

import (
    "chat_backend/internal/auth"
    "github.com/gin-gonic/gin"
    "github.com/gorilla/websocket"
    "github.com/golang-jwt/jwt/v5"
    "net/http"
)

var Clients = make(map[uint]*websocket.Conn)

var upgrader = websocket.Upgrader{
    CheckOrigin: func(r *http.Request) bool {
        return true
    },
}

func WebSocketHandler(jwtSecret string) gin.HandlerFunc {
    return func(c *gin.Context) {

        // Token авах
        tokenStr := c.Query("token")
        token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
            return []byte(jwtSecret), nil
        })
        if err != nil || !token.Valid {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
            return
        }

        claims := token.Claims.(jwt.MapClaims)
        userID := uint(claims["user_id"].(float64))

        // WebSocket болгож upgrade
        conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
        if err != nil {
            return
        }

        // Хэрэглэгчийг map-д хадгалах
        Clients[userID] = conn

        // Мессежүүдийг сонсох (optional)
        for {
            _, msg, err := conn.ReadMessage()
            if err != nil {
                delete(Clients, userID)
                conn.Close()
                break
            }

            // Хүсвэл энд message broadcast хийх боломжтой
            println(string(msg))
        }
    }
}
