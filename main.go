package main

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/websocket"
)

var clients = make(map[*websocket.Conn]bool)
var broadcast = make(chan string)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func watchFile(filename string) {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}

	defer file.Close()

	file.Seek(0, io.SeekEnd)
	reader := bufio.NewReader(file)

	for {
		line, err := reader.ReadString('\n')

		if err != nil {
			time.Sleep(500 * time.Millisecond)
			continue
		}

		broadcast <- line
	}
}

func handleConnections(w http.ResponseWriter, r *http.Request) {
	fmt.Println("WebSocket connection attempt...")
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("WebSocket connected!")
	clients[ws] = true

	defer func() {
		fmt.Println("WebSocket disconnected!")
		delete(clients, ws)
		ws.Close()
	}()

	for {
		time.Sleep(time.Second)
	}
}

func handleMessages() {
	for {
		msg := <-broadcast

		for client := range clients {
			client.WriteMessage(websocket.TextMessage, []byte(msg))
		}
	}
}
func main() {

	go watchFile(`C:\laragon\www\kost-tracker\storage\logs\laravel.log`)

	go handleMessages()

	// http.Handle("/", http.FileServer(h))
	http.HandleFunc("/ws", handleConnections)

	fmt.Println("server started at :9080")

	http.ListenAndServe(":9080", nil)
}
