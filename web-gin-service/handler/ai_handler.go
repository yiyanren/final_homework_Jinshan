package handler

import (
	"net/http"

	"web-gin-service/pb"

	"github.com/gin-gonic/gin"
)

// Chat godoc
// POST /api/hr/ai/chat
func Chat(c *gin.Context) {
	hrID := mustUserID(c)
	var body struct {
		Message string `json:"message"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.Message == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "消息不能为空"})
		return
	}
	resp, err := GrpcClient.Chat(c.Request.Context(), &pb.ChatRequest{
		HrID:    hrID,
		Message: body.Message,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// GetChatHistory godoc
// GET /api/hr/ai/history
func GetChatHistory(c *gin.Context) {
	hrID := mustUserID(c)
	resp, err := GrpcClient.GetChatHistory(c.Request.Context(), &pb.GetChatHistoryRequest{HrID: hrID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}
