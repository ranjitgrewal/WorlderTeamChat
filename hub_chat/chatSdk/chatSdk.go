package chatSdk

import (
	"log"
	"sync"
	"errors"
	"os"
	"fmt"
	"encoding/json"
	"github.com/gorilla/websocket"
)

// Hub maintains the set of active clients and Broadcasts messages to them.
type Hub struct {
	// Registered clients.
	Clients map[*Client]bool

	// Inbound messages from the clients.
	//Broadcast chan []byte

	// Register requests from the clients.
	Register chan *Client

	// Unregister requests from clients.
	Unregister chan *Client

	mu sync.RWMutex // Mutex to protect concurrent access to clients map
}

func NewHub() *Hub {
	return &Hub{
		//Broadcast:  make(chan []byte),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
		Clients:    make(map[*Client]bool),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			fmt.Println("h.Register")
			h.mu.Lock()
			h.Clients[client] = true
			h.mu.Unlock()
		case client := <-h.Unregister:
			fmt.Println("h.unRegister,Closing Client connection")
			h.mu.Lock()
			if _, ok := h.Clients[client]; ok {
				delete(h.Clients, client)
				close(client.Send)
			}
			h.mu.Unlock()
		default:
		}
	}
}

// Client is a middleman between the websocket connection and the hub.
type ClientConfig struct {
	Endpoint        string         // ws://localhost:8080/ws
	API_Key         string       
}

// NewClient initializes SDK
func NewClient(cfg ClientConfig) *Client {
	//Check the APIKey
	key:=cfg.API_Key
	chatSdk_Key := os.Getenv("chatSdk_Key")
	if key != chatSdk_Key{
		fmt.Println("Incorrect API Key")
		return nil
	}
	// Connect to server WebSocket
	conn, _, err := websocket.DefaultDialer.Dial(cfg.Endpoint, nil)
	if err != nil {
		return nil
	}
	return &Client{
		cfg:    cfg,
		Conn: conn,
	}
}
type Client struct {
	cfg     ClientConfig
	Hub *Hub
	// The websocket connection.
	Conn *websocket.Conn

	// Buffered channel of outbound messages.
	Send chan []byte
}

// SendMessage sends real-time message from client to hub
func (c *Client) SendMessage(Type string,Text string) error {
	if c.Conn == nil {
		return errors.New("websocket not connected")
	}
	msg := Message{
		Type :  Type,
		Text:   Text,
	}
	fmt.Println(msg.Text)
	return c.Conn.WriteJSON(msg)
}
type Message struct {
	Type    string `json:"type"`
	Text    string `json:"text"`
}

// readPump pumps messages from the websocket connection to the hub.
func (c *Client) ReadPump() {
	fmt.Println("Inside ReadPump")
	if c.Conn == nil {
		fmt.Println("Cannot read:websocket not connected")
		return
	}
	defer func() {
		c.Hub.Unregister <- c
		c.Conn.Close()
	}()
	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("error: %v", err)
			}
			break
		}
		var m Message
		if err := json.Unmarshal(message, &m); err != nil {
            log.Println("Error: " + err.Error());
            return
            }
		if m.Type == "Close"{
			fmt.Println("Closing client ws.......")
			c.Hub.mu.Lock()
			if _, ok := c.Hub.Clients[c]; ok {
				delete(c.Hub.Clients, c)
				close(c.Send)
			}
			c.Hub.mu.Unlock()
		}
		fmt.Println(m.Type," message in ReadPump..... ",string(m.Text))
		//c.Hub.Broadcast <- []byte(m.Text)
	}
}

// writePump pumps messages from the hub to the websocket connection.
func (c *Client) WritePump() {
	fmt.Println("Inside WritePump")
	if c.Conn == nil {
		fmt.Println("Cannot write:websocket not connected")
		return
	}
	defer func() {
		c.Conn.Close()
	}()
	for message := range c.Send {
		fmt.Println("c.Send in WritePump")
		err := c.Conn.WriteMessage(websocket.TextMessage, message)
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("error: %v", err)
			}
			break
		}
		fmt.Println("c.Send in WritePump send",message)
	}
}

func (c *Client) Close(){
	err :=c.SendMessage("Close","Leaving chat")
	if err !=nil{
	 	fmt.Println("Error Sending message to close...........")
	 }
	 fmt.Println("Chat Closed...........")
}