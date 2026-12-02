package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

// Настройки для обновления соединения
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// Хранилище клиентов
type Hub struct {
	mu      sync.Mutex
	clients map[*websocket.Conn]bool
}

// Отправка сообщения всем клиентам
func (h *Hub) broadcast(msg []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients {
		c.WriteMessage(websocket.TextMessage, msg)
	}
}

// Обработка нового клиента
func (h *Hub) handler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	// Добавляем клиента в список
	h.mu.Lock()
	h.clients[conn] = true
	h.mu.Unlock()

	// Когда клиент отключается, удаляем его
	defer func() {
		h.mu.Lock()
		delete(h.clients, conn)
		h.mu.Unlock()
		conn.Close()
	}()

	// Бесконечно читаем сообщения от клиента
	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			return // если ошибка (клиент ушел), выходим из цикла
		}
		h.broadcast(msg) // рассылаем всем
	}
}

func main() {
	hub := &Hub{clients: map[*websocket.Conn]bool{}}
	http.HandleFunc("/ws", hub.handler)
	fmt.Println("WebSocket сервер на :8083")
	log.Fatal(http.ListenAndServe(":8083", nil))
}
