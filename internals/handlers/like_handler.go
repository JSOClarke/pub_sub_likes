package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type LikeRequest struct {
	UserTo   string `json:"userto" binding: "required"`
	UserFrom string `json:"userfrom" binding: "required"`
	Type     string `json:"type" binding: "required"`
}

func (h *Handlers) CreatePublishLike(c *gin.Context) {
	var body LikeRequest

	err := c.ShouldBindJSON(&body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	content, err := json.Marshal(body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	//forward to the brokers so that we can push to the subscribers through the websockets.
	count, err := h.Broker.SubscriberCount("user_noti")
	if err != nil {
		panic("topic not created")
	}
	fmt.Println("TO be sent to ", count, "clients")
	h.Broker.Publish("user_noti", content)
}
