package main

import (
    "fmt"
    "net"
)

func broadcast(sender net.Conn, message string) {
    historyMu.Lock()
    history = append(history, message)
    historyMu.Unlock()

    room := getRoomOfClient(sender)
    if room == nil {
        return
    }

    for _, client := range room.Clients {
        fmt.Fprintln(client, message)
    }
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
func addClientToRoom(roomName string, conn net.Conn) {
    for i := range rooms {
        if rooms[i].Name == roomName {
            rooms[i].Clients = append(rooms[i].Clients, conn)
            return
        }
    }
}
func getRoomOfClient(conn net.Conn) *Room {
    for i := range rooms {
        for _, c := range rooms[i].Clients {
            if c == conn {
                return &rooms[i]
            }
        }
    }
    return nil
}
func removeClientFromRoom(conn net.Conn) {
    for i := range rooms {
        for j, c := range rooms[i].Clients {
            if c == conn {
                rooms[i].Clients = append(rooms[i].Clients[:j], rooms[i].Clients[j+1:]...)
                return
            }
        }
    }
}
