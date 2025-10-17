package handlers

import (
	"chat_proto/internals/brokers"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

type WSMessage struct {
	Action  string `json : "action" binding : "required"`
	Topic   string `json : "topic" binding : "required"`
	Content string `json : content binding : "required`
}

type Handlers struct {
	Broker *brokers.Broker
}

// Spawns each time client accesses the websocket upgrade (url)?

func NewHandlers(b *brokers.Broker) *Handlers {
	return &Handlers{Broker: b}
}
func (h *Handlers) InitWebSocketConn(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		c.JSON(http.StatusPreconditionFailed, gin.H{"error": err.Error()})
	}
	defer conn.Close()
	for {
		msg_type, msg, err := conn.ReadMessage()
		if err != nil {
			panic("issue reading the message,")
		}

		fmt.Println("msg_type", msg_type)
		fmt.Println("msg", string(msg))
		// I believe we would marshall this so that we can use the elements of the json
		var wsmessage WSMessage

		err = json.Unmarshal(msg, &wsmessage)
		if err != nil {
			panic("Unable to marshall into the VSMsg type")
		}
		fmt.Println("Unmarshalled:", wsmessage.Action)

		switch wsmessage.Action {
		case "subscribe":
			fmt.Println("Recieved Subscribe")
			h.Broker.Subscribe(wsmessage.Topic, conn)
			count, err := h.Broker.SubscriberCount(wsmessage.Topic)
			if err != nil {
				fmt.Println("Error on the subcount")
			}
			fmt.Println("New Sub count ->", count)
		case "publish":
			fmt.Println("Recieved Publish to", wsmessage.Topic)
			h.Broker.Publish(wsmessage.Topic, []byte(wsmessage.Content))
		}

	}

}
