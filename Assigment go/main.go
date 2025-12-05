
package main

import (
    "fmt"
    "log"
    "net"
    "net/rpc"
    "sync"
)

type Message struct {
    From string
    Text string
}

type ChatServer struct {
    clients map[string]chan Message
    mutex   sync.Mutex
}

func NewChatServer() *ChatServer {
    return &ChatServer{
        clients: make(map[string]chan Message),
    }
}

func (s *ChatServer) Join(userID string, reply *chan Message) error {
    s.mutex.Lock()
    userChan := make(chan Message, 10)
    s.clients[userID] = userChan
    s.mutex.Unlock()

    s.broadcast(Message{
        From: "SERVER",
        Text: fmt.Sprintf("User %s joined", userID),
    }, userID)

    *reply = userChan
    return nil
}

func (s *ChatServer) Send(msg Message, reply *bool) error {
    s.broadcast(msg, msg.From)
    *reply = true
    return nil
}

func (s *ChatServer) broadcast(msg Message, exclude string) {
    s.mutex.Lock()
    defer s.mutex.Unlock()

    for id, ch := range s.clients {
        if id == exclude {
            continue
        }
        ch <- msg
    }
}

func main() {
    server := NewChatServer()
    rpc.Register(server)

    ln, err := net.Listen("tcp", ":9000")
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println("Server running on port 9000...")

    for {
        conn, _ := ln.Accept()
        go rpc.ServeConn(conn)
    }
}