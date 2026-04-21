package handler

import (
	"encoding/json"
	"io"
	"sync"

	"github.com/gin-gonic/gin"
)

type SSEBroker struct {
	clients  map[chan string]bool
	mutex    sync.Mutex
	Notifier chan string
}

var DashboardBroker = &SSEBroker{
	clients:  make(map[chan string]bool),
	Notifier: make(chan string, 100),
}

func (b *SSEBroker) Start() {
	for {
		msg := <-b.Notifier
		b.mutex.Lock()
		for clientChan := range b.clients {
			select {
			case clientChan <- msg:
			default:
			}
		}
		b.mutex.Unlock()
	}
}

func (b *SSEBroker) BroadcastJSON(event string, data interface{}) {
	payload, err := json.Marshal(map[string]interface{}{
		"type": event,
		"data": data,
	})
	if err == nil {
		select {
		case b.Notifier <- string(payload):
		default:
		}
	}
}

func (b *SSEBroker) HandleSSE(c *gin.Context) {
	clientChan := make(chan string, 10)
	
	b.mutex.Lock()
	b.clients[clientChan] = true
	b.mutex.Unlock()

	defer func() {
		b.mutex.Lock()
		delete(b.clients, clientChan)
		close(clientChan)
		b.mutex.Unlock()
	}()

	c.Stream(func(w io.Writer) bool {
		select {
		case <-c.Request.Context().Done():
			return false
		case msg := <-clientChan:
			c.SSEvent("message", msg)
			return true
		}
	})
}
