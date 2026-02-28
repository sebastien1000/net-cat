package main

import (
	"fmt"
	"net"
	"os"
	"sync"
)

type Room struct {
	Name    string
	Clients []net.Conn
}

var (
	clients   []net.Conn
	clientsMu sync.Mutex

	names   []string
	namesMu sync.Mutex

	history   []string
	historyMu sync.Mutex
)
var rooms []Room

func startServer(port string, maxClients int) {

	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		fmt.Println("Erreur:", err)
		os.Exit(1)
	}

	defer listener.Close()

	fmt.Println("Écoute sur le port:" + port)
	rooms = append(rooms, Room{Name: "general"})

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Erreur connexion:", err)
			continue
		}

		clientsMu.Lock()
		if len(clients) >= maxClients {
			clientsMu.Unlock()
			fmt.Fprintln(conn, "Le serveur est saturé. Veuillez réessayer plus tard.")
			conn.Close()
			continue
		}
		clientsMu.Unlock()

		logVerbose("Nouveau client connecté : " + conn.RemoteAddr().String())

		go handleClient(conn)
	}
}
var verboseMode bool
var logFile *os.File

func SetVerbose(v bool) {
    verboseMode = v
}

func logVerbose(msg string) {
    if verboseMode {
        fmt.Println("[INFO]", msg)
    }
	if logFile != nil { 
		logFile.WriteString(msg + "\n") }
}
func InitLogFile(path string) {
    f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
    if err != nil {
        fmt.Println("Erreur ouverture fichier log:", err)
        return
    }
    logFile = f
}
