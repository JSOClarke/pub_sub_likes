package main

import (
	"chat_proto/internals/brokers"
	"chat_proto/internals/handlers"

	"github.com/gin-gonic/gin"
)

// Handler for the /like endpoints, we need to take the body which will be the

func main() {
	broker := brokers.NewBroker()
	broker.AddTopic("user_noti")
	handlerx := handlers.NewHandlers(broker)
	r := gin.Default()
	r.POST("/like", handlerx.CreatePublishLike)
	r.GET("/ws", handlerx.InitWebSocketConn)
	r.Run(":4001")

}
