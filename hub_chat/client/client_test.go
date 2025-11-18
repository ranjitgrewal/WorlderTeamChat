package main

import (
        "testing"
		"chatSdk"
		"fmt"

)


func TestClientConnect(t *testing.T) {
	fmt.Println("Testing Client Connect...........")
	client := chatSdk.NewClient(chatSdk.ClientConfig{
		Endpoint:         "ws://example.com:8080/ws",
		API_Key:			"letsTalk123",
	})	
      if client ==nil{
		t.Error("Client connect error")
	}

}
func TestClientConnectInvalidAPIKey(t *testing.T) {
	fmt.Println("Testing Invalid API Key Client Connect...........")

	client := chatSdk.NewClient(chatSdk.ClientConfig{
		Endpoint:         "ws://example.com:8080/ws",
		API_Key:			"letsNoTalk123",
	})	
      if client != nil{
		return 
	}

}
func TestClientSendMessage(t *testing.T) {
	fmt.Println("Testing Client SendMessage...........")
	client := chatSdk.NewClient(chatSdk.ClientConfig{
		Endpoint:         "ws://example.com:8080/ws",
		API_Key:			"letsTalk123",
	})	
    err:=client.SendMessage("General","Hi to chat")
	if err !=nil{
		t.Error("Error Sending message to chat...........")
	}

}

func TestClientClose(t *testing.T) {
	fmt.Println("Testing Client SendMessage...........")
	client := chatSdk.NewClient(chatSdk.ClientConfig{
		Endpoint:         "ws://example.com:8080/ws",
		API_Key:			"letsTalk123",
	})	
    client.Close()

}