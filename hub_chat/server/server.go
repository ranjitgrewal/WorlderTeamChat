package main

import (
	"fmt"
	"log"
	"net/http"
	//"time"
	//"encoding/json"
	"github.com/gorilla/websocket"	
	chatSdk "chatSdk"

)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for simplicity in example
	},
}

func ServeWs(hub *chatSdk.Hub, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}
	fmt.Println("Creating client ..........")
	
	client := &chatSdk.Client{Hub: hub, Conn: conn, Send: make(chan []byte, 256)}
	client.Hub.Register <- client
	go client.ReadPump()
	go client.WritePump()
}

func main() {
	hub := chatSdk.NewHub()
	go hub.Run()
	http.HandleFunc("/realtime", func(w http.ResponseWriter, r *http.Request) {
	ServeWs(hub, w, r)
	})

	log.Println("Server started on :8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal("ListenAndServe: ", err)
	}
}