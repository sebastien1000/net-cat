package main

import (
    "fmt"
    "net"
)

func broadcast(message string) {
    historyMu.Lock()
    history = append(history, message)
    historyMu.Unlock()

    clientsMu.Lock()
    for _, client := range clients {
        fmt.Fprintln(client, message)
    }
    clientsMu.Unlock()
}

func getConnByName(target string) net.Conn {
    namesMu.Lock()
    clientsMu.Lock()
    defer namesMu.Unlock()
    defer clientsMu.Unlock()

    for i, n := range names {
        if n == target {
            return clients[i]
        }
    }
    return nil
}
