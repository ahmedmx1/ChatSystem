package main

import (
	"fmt"
	"net"
	"net/rpc"
	"sync"
	"time"
)

// Message represents a chat message
type Message struct {
	Username  string
	Content   string
	Timestamp time.Time
}

// Client represents a connected client
type Client struct {
	Username string
	Channel  chan Message
}

// ChatService is our RPC service
type ChatService struct {
	mu       sync.Mutex
	messages []Message
	clients  map[string]*Client // Map of username to client
}

// SendMessageArgs represents the arguments for sending a message
type SendMessageArgs struct {
	Username string
	Content  string
}

// JoinArgs represents the arguments for joining the chat
type JoinArgs struct {
	Username string
}

// NewChatService creates a new chat service
func NewChatService() *ChatService {
	return &ChatService{
		messages: make([]Message, 0),
		clients:  make(map[string]*Client),
	}
}

// Join is called when a client connects
func (c *ChatService) Join(args *JoinArgs, reply *[]Message) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Create new client with a channel
	client := &Client{
		Username: args.Username,
		Channel:  make(chan Message, 100),
	}
	c.clients[args.Username] = client

	// Log the join
	fmt.Printf("[%s] User %s joined\n", time.Now().Format("15:04:05"), args.Username)

	// Broadcast join notification to all OTHER clients
	joinMsg := Message{
		Username:  "System",
		Content:   fmt.Sprintf("User %s joined", args.Username),
		Timestamp: time.Now(),
	}

	// Add to message history
	c.messages = append(c.messages, joinMsg)

	// Broadcast to all clients except the one joining
	for username, client := range c.clients {
		if username != args.Username {
			select {
			case client.Channel <- joinMsg:
			default:
				// Channel full, skip
			}
		}
	}

	// Return chat history to the joining client
	*reply = make([]Message, len(c.messages)-1) // Exclude the join message
	copy(*reply, c.messages[:len(c.messages)-1])

	return nil
}

// SendMessage is the RPC method for sending messages
func (c *ChatService) SendMessage(args *SendMessageArgs, reply *bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Create new message with timestamp
	msg := Message{
		Username:  args.Username,
		Content:   args.Content,
		Timestamp: time.Now(),
	}

	// Add to message list
	c.messages = append(c.messages, msg)

	// Log the message
	fmt.Printf("[%s] %s: %s\n", msg.Timestamp.Format("15:04:05"), msg.Username, msg.Content)

	// Broadcast to all clients EXCEPT the sender
	for username, client := range c.clients {
		if username != args.Username {
			select {
			case client.Channel <- msg:
			default:
				// Channel full, skip
			}
		}
	}

	*reply = true
	return nil
}

// GetUpdates is called by clients to receive broadcast messages
func (c *ChatService) GetUpdates(username string, reply *Message) error {
	c.mu.Lock()
	client, exists := c.clients[username]
	c.mu.Unlock()

	if !exists {
		return fmt.Errorf("client not found")
	}

	// Block until a message is available
	msg := <-client.Channel
	*reply = msg

	return nil
}

// Leave is called when a client disconnects
func (c *ChatService) Leave(username string, reply *bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Remove client
	if client, exists := c.clients[username]; exists {
		close(client.Channel)
		delete(c.clients, username)

		// Log the leave
		fmt.Printf("[%s] User %s left\n", time.Now().Format("15:04:05"), username)

		// Broadcast leave notification to all remaining clients
		leaveMsg := Message{
			Username:  "System",
			Content:   fmt.Sprintf("User %s left", username),
			Timestamp: time.Now(),
		}

		c.messages = append(c.messages, leaveMsg)

		for _, client := range c.clients {
			select {
			case client.Channel <- leaveMsg:
			default:
				// Channel full, skip
			}
		}
	}

	*reply = true
	return nil
}

func main() {
	// Listen on port 1234
	listener, err := net.Listen("tcp", "127.0.0.1:1234")
	if err != nil {
		fmt.Println("Error starting server:", err)
		return
	}

	fmt.Println("Chat server running on port 1234...")

	// Register service with RPC
	chatService := NewChatService()
	rpc.Register(chatService)

	// Accept connections forever
	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting connection:", err)
			continue
		}
		// ServeConn runs the server on a single connection
		go rpc.ServeConn(conn)
	}
}
