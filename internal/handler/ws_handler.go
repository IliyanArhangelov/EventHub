package handler

import (
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

// Променливи за управление на връзките
var (
	// Upgrader превръща обикновена HTTP връзка в WebSocket
	upgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true // Разрешаваме връзка от React (localhost:5173)
		},
	}
	// Списък с всички свързани клиенти (браузъри)
	clients   = make(map[*websocket.Conn]bool)
	broadcast = make(chan Message) // Канал за съобщения
	mutex     = sync.Mutex{}       // Защита при писане в map-а
)

// Message структура, която пращаме към React
type Message struct {
	Type    string `json:"type"`     // напр. "ticket_update"
	EventID int64  `json:"event_id"` // Кое събитие е променено
}

// HandleConnections - тук React се свързва
func HandleConnections(w http.ResponseWriter, r *http.Request) {
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Error upgrading to WebSocket:", err)
		return
	}
	// Затваряме връзката, когато функцията приключи
	defer ws.Close()

	// Добавяме клиента в списъка
	mutex.Lock()
	clients[ws] = true
	mutex.Unlock()

	log.Println("New WebSocket client connected")

	// Слушаме за съобщения (дори да не очакваме такива от клиента, трябва да държим връзката отворена)
	for {
		var msg Message
		err := ws.ReadJSON(&msg)
		if err != nil {
			log.Printf("Client disconnected: %v", err)
			mutex.Lock()
			delete(clients, ws)
			mutex.Unlock()
			break
		}
	}
}

// BroadcastMessages - тази функция се върти постоянно и праща съобщения на всички
func HandleMessages() {
	for {
		// Чакаме съобщение от канала
		msg := <-broadcast

		// Пращаме го на всички свързани клиенти
		mutex.Lock()
		for client := range clients {
			err := client.WriteJSON(msg)
			if err != nil {
				log.Printf("Error writing to client: %v", err)
				client.Close()
				delete(clients, client)
			}
		}
		mutex.Unlock()
	}
}

// SendUpdateNotification - тази функция ще я викаме от BookingHandler
func SendUpdateNotification(eventID int64) {
	msg := Message{
		Type:    "ticket_update",
		EventID: eventID,
	}
	broadcast <- msg
}
