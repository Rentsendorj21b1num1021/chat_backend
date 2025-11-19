package message

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	Service *Service
}

func NewHandler(s *Service) *Handler {
	return &Handler{Service: s}
}

func (h *Handler) SendMessage(c *gin.Context) {
	var req struct {
		RecipientID uint   `json:"recipient_id"`
		Content     string `json:"content"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
		return
	}

	// sender_id гаргаж авах (middleware-аас ирсэн)
	senderID := c.MustGet("user_id").(uint)

	msg, err := h.Service.SendMessage(senderID, req.RecipientID, req.Content)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Хүлээн авагчид realtime дамжуулах
	if conn, ok := Clients[req.RecipientID]; ok {
		conn.WriteJSON(msg)
	}

	c.JSON(http.StatusOK, msg)
}

func (h *Handler) GetMessages(c *gin.Context) {
    otherUserIDParam := c.Query("id")
    if otherUserIDParam == "" {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "id query parameter is required",
        })
        return
    }

    otherUserID, err := strconv.Atoi(otherUserIDParam)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "id must be a valid number",
        })
        return
    }

    currentUserID := c.MustGet("user_id").(uint)

    msgs, err := h.Service.GetMessages(currentUserID, uint(otherUserID))
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": err.Error(),
        })
        return
    }

    c.JSON(http.StatusOK, msgs)
}
