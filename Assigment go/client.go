
package main

import (
    "fmt"
    "log"
    "net/rpc"
)

type Message struct {
    From string
    Text string
}

func main() {

    client, err := rpc.Dial("tcp", "localhost:9000")
    if err != nil {
        log.Fatal(err)
    }

    var userID string
    fmt.Print("Enter your ID: ")
    fmt.Scanln(&userID)

    var msgChan chan Message
    err = client.Call("ChatServer.Join", userID, &msgChan)
    if err != nil {
        log.Fatal(err)
    }

    // استقبال الرسائل
    go func() {
        for m := range msgChan {
            fmt.Printf("[%s]: %s\n", m.From, m.Text)
        }
    }()

    // إرسال الرسائل
    for {
        var text string
        fmt.Print("> ")
        fmt.Scanln(&text)

        client.Call("ChatServer.Send", Message{From: userID, Text: text}, nil)
    }
}