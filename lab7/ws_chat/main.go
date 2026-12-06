// task6, web-socket chat
package main

import (
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true }, // для лабы — пускаем всех
}

// hub хранит всех подключённых клиентов.
type hub struct {
	mu      sync.Mutex
	clients map[*websocket.Conn]struct{}
}

func newHub() *hub {
	return &hub{clients: make(map[*websocket.Conn]struct{})}
}

func (h *hub) add(c *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.clients[c] = struct{}{}
}

func (h *hub) remove(c *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.clients, c)
}

// шлёт msg всем клиентам, кроме отправителя.
func (h *hub) broadcast(msg []byte, sender *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients {
		if c == sender {
			continue
		}
		if err := c.WriteMessage(websocket.TextMessage, msg); err != nil {
			log.Printf("broadcast: %v — отключаю клиента", err)
			c.Close()
			delete(h.clients, c)
		}
	}
}

func main() {
	h := newHub()

	// отдаём HTML-клиент
	http.Handle("/", http.FileServer(http.Dir("ws_chat/static")))

	// WebSocket endpoint
	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("upgrade: %v", err)
			return
		}
		defer conn.Close()

		h.add(conn)
		defer h.remove(conn)
		log.Printf("клиент подключился: %s", conn.RemoteAddr())

		for {
			_, msg, err := conn.ReadMessage()
			if err != nil {
				log.Printf("read: %v", err)
				return
			}
			log.Printf("сообщение: %s", msg)
			h.broadcast(msg, conn)
		}
	})

	log.Println("WebSocket-чат на http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
