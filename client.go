package main

import (
	"bufio"
	"fmt"
	"log"
	"net/rpc"
	"os"
	"strings"
	"sync"
	"time"
)

// Message represents a chat message
type Message struct {
	Username  string
	Content   string
	Timestamp time.Time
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

// printMessage prints a single message
func printMessage(msg Message) {
	fmt.Printf("%s: %s\n", msg.Username, msg.Content)
}

// receiveMessages continuously listens for broadcast messages
func receiveMessages(client *rpc.Client, username string, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		var msg Message
		err := client.Call("ChatService.GetUpdates", username, &msg)
		if err != nil {
			// Connection lost or server closed
			fmt.Println("\nConnection to server lost.")
			os.Exit(1)
		}

		// Clear current line and print the received message
		fmt.Print("\r\033[K")
		printMessage(msg)
		fmt.Printf("%s: ", username)
	}
}

func main() {
	// Connect to server
	client, err := rpc.Dial("tcp", "127.0.0.1:1234")
	if err != nil {
		log.Fatal("Error connecting to server:", err)
	}
	defer client.Close()

	fmt.Println("Connected to server\n")

	// Get username
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter your username: ")
	username, err := reader.ReadString('\n')
	if err != nil {
		log.Fatal("Error reading username:", err)
	}
	username = strings.TrimSpace(username)

	if username == "" {
		log.Fatal("Username cannot be empty")
	}

	// Join the chat
	joinArgs := JoinArgs{Username: username}
	var history []Message
	err = client.Call("ChatService.Join", &joinArgs, &history)
	if err != nil {
		log.Fatal("Error joining chat:", err)
	}

	// Display existing messages
	if len(history) > 0 {
		fmt.Println("\n--- Chat History ---")
		for _, msg := range history {
			printMessage(msg)
		}
		fmt.Println("--------------------\n")
	}

	fmt.Println("Type 'exit' to quit.\n")

	// Start goroutine to receive broadcast messages
	var wg sync.WaitGroup
	wg.Add(1)
	go receiveMessages(client, username, &wg)

	// Main loop - send messages
	for {
		fmt.Printf("%s: ", username)
		message, err := reader.ReadString('\n')
		if err != nil {
			log.Println("Error reading input:", err)
			continue
		}

		message = strings.TrimSpace(message)

		// Check for exit command
		if message == "exit" {
			fmt.Println("Goodbye!")

			// Notify server of leaving
			var reply bool
			client.Call("ChatService.Leave", username, &reply)
			break
		}

		// Skip empty messages
		if message == "" {
			continue
		}

		// Send message to server
		args := SendMessageArgs{
			Username: username,
			Content:  message,
		}
		var reply bool

		err = client.Call("ChatService.SendMessage", &args, &reply)
		if err != nil {
			log.Println("Error sending message:", err)
			fmt.Println("Server may be down.")
			continue
		}
	}
}
