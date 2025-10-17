package brokers

import (
	"errors"
	"fmt"
	"sync"

	"github.com/gorilla/websocket"
)

type Broker struct {
	Subscribers map[string][]*websocket.Conn // key is the topics and the channel will take in a generics so we can use for other sorts of notis
	mu          sync.RWMutex
}

func NewBroker() *Broker {
	return &Broker{Subscribers: make(map[string][]*websocket.Conn)}
}

func (b *Broker) AddTopic(topic string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, exist := b.Subscribers[topic]; exist {
		return errors.New("topic: " + topic + ", already exists")
	}
	b.Subscribers[topic] = []*websocket.Conn{}
	return nil
}

// Instead of using channels we are going to be using websockets to send the concurrent messages to the subscribes.
func (b *Broker) Publish(topic string, content []byte) error {
	if _, exist := b.Subscribers[topic]; !exist {
		return errors.New("topic provided is not valid to publish to")
	}

	count := 0
	for _, i := range b.Subscribers[topic] {
		i.WriteMessage(1, []byte("Content has been sent to the subs"+string(content)))
		count++
	}
	fmt.Println("Number of messages sent", count)
	return nil
}

// Subs to the given topic with the given websocket.connection pointer
func (b *Broker) Subscribe(topic string, conn *websocket.Conn) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, exist := b.Subscribers[topic]; !exist {
		b.Subscribers[topic] = []*websocket.Conn{}
	}
	b.Subscribers[topic] = append(b.Subscribers[topic], conn)
}

// Returns the number of subcribers for a given topic
func (b *Broker) SubscriberCount(topic string) (int, error) {
	if _, exist := b.Subscribers[topic]; !exist {
		return 0, errors.New("invalid topic provided")
	}

	return len(b.Subscribers[topic]), nil
}
