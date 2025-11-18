package main

import (
	"fmt"
	//"time"
	//"encoding/json"
	chatSdk "chatSdk"
	//"github.com/gorilla/websocket"
)

func main() {
	client := chatSdk.NewClient(chatSdk.ClientConfig{
		Endpoint:         "ws://example.com:8080/realtime",
		API_Key:			"letsTalk123",
	})	
	if client ==nil{
		return
	}
	// Send a real-time message
	fmt.Println("Welcome, you are connected to chat! ")
	err:=client.SendMessage("General","Hi to chat")
	if err !=nil{
		fmt.Println("Error Sending message to chat...........")
	}
	client.Close()
	//select{}
}
