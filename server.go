package main

import (
    "fmt"
    "net"
    "os"
    "sync"
)

var (
    clients   []net.Conn
    clientsMu sync.Mutex

    names   []string
    namesMu sync.Mutex

    history   []string
    historyMu sync.Mutex
)

func startServer(port string) {
    listener, err := net.Listen("tcp", ":"+port)
    if err != nil {
        fmt.Println("Erreur:", err)
        os.Exit(1)
    }
    defer listener.Close()

    fmt.Println("Écoute sur le port:" + port)

    for {
        conn, err := listener.Accept()
        if err != nil {
            fmt.Println("Erreur connexion:", err)
            continue
        }

        clientsMu.Lock()
        if len(clients) >= 10 {
            clientsMu.Unlock()
            fmt.Fprintln(conn, "Le serveur est saturé. Veuillez réessayer plus tard.")
            conn.Close()
            continue
        }
        clientsMu.Unlock()

        fmt.Println("Nouveau client connecté!", conn.RemoteAddr())
        go handleClient(conn)
    }
}
