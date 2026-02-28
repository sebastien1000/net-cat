package main

import (
    "fmt"
    "net"
)

// Envoie un message à tous les clients sauf l'expéditeur
func broadcast(sender net.Conn, message string) {
    clientsMu.Lock()
    defer clientsMu.Unlock()

    historyMu.Lock()
    history = append(history, message)
    historyMu.Unlock()

    for _, c := range clients {
        if c != sender {
            fmt.Fprintln(c, message)
        }
    }
}
