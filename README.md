# Real-Time RPC Chat System

A simple chat application using Go RPC with real-time broadcasting via goroutines and channels.

## Features

- Real-time message broadcasting to all clients
- Join/leave notifications
- No self-echo (users don't see their own messages)
- Chat history for new users
- Thread-safe with mutex synchronization

## How to Run

### Start Server
```bash
go run server.go
```

### Start Clients (in separate terminals)
```bash
go run client.go
```

Enter a username when prompted. Type messages to chat, or `exit` to quit.

## Architecture

**Server:**
- Manages connected clients using a map
- Each client has a buffered channel for receiving messages
- Uses mutex to protect shared data
- Broadcasts messages via channels (no self-echo)

**Client:**
- Main goroutine: reads user input and sends messages
- Receive goroutine: listens for broadcast messages from server

## RPC Methods

- `Join(username)` - Register client, get chat history
- `SendMessage(username, content)` - Broadcast message to others
- `GetUpdates(username)` - Blocking call to receive broadcasts
- `Leave(username)` - Unregister client
