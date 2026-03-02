package main

import (
	"fmt"
	"net"
	"os"
	"sync"
	"time"
)

type Client struct {
	Conn net.Conn
	Name string
	Room string
}

type Room struct {
	Name string
}

var (
	clients   []Client
	clientsMu sync.Mutex

	history   []string
	historyMu sync.Mutex

	rooms   []Room
	roomsMu sync.Mutex

	verboseMode   bool
	logFileHandle *os.File
)

func SetVerbose(v bool) {
	verboseMode = v
}

func InitLogFile(path string) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		fmt.Println("Erreur ouverture fichier log :", err)
		return
	}
	logFileHandle = f
	LogEvent("Fichier de log initialisé : " + path)
}

func LogEvent(msg string) {
	timestamp := time.Now().Format("02/01/2006 15:04:05")
	line := "[" + timestamp + "] " + msg

	if verboseMode {
		fmt.Println(line)
	}

	if logFileHandle != nil {
		logFileHandle.WriteString(line + "\n")
	}
}

func startServer(port string, maxClients int) {
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		LogEvent("Erreur écoute : " + err.Error())
		os.Exit(1)
	}

	defer listener.Close()

	LogEvent("Serveur en écoute sur le port " + port)

	rooms = append(rooms, Room{Name: "general"})

	for {
		conn, err := listener.Accept()
		if err != nil {
			LogEvent("Erreur accept : " + err.Error())
			continue
		}

		clientsMu.Lock()
		if len(clients) >= maxClients {
			clientsMu.Unlock()
			fmt.Fprintln(conn, "Le serveur est saturé. Veuillez réessayer plus tard.")
			LogEvent("Connexion refusée (serveur plein) : " + conn.RemoteAddr().String())
			conn.Close()
			continue
		}
		clients = append(clients, Client{
			Conn: conn, Name: "",
			Room: "general",
		})
		clientsMu.Unlock()

		LogEvent("Nouveau client connecté : " + conn.RemoteAddr().String())

		go handleClient(conn)
	}
}

func setClientRoom(conn net.Conn, roomName string) {
	clientsMu.Lock()
	defer clientsMu.Unlock()

	for i := range clients {
		if clients[i].Conn == conn {
			clients[i].Room = roomName
			return
		}
	}
}

func getClientRoom(conn net.Conn) string {
	clientsMu.Lock()
	defer clientsMu.Unlock()

	for _, c := range clients {
		if c.Conn == conn {
			return c.Room
		}
	}
	return "general"
}

func getConnByName(name string) net.Conn {
	clientsMu.Lock()
	defer clientsMu.Unlock()

	for _, c := range clients {
		if c.Name == name {
			return c.Conn
		}
	}
	return nil
}

func getNameByConn(conn net.Conn) string {
	clientsMu.Lock()
	defer clientsMu.Unlock()

	for _, c := range clients {
		if c.Conn == conn {
			return c.Name
		}
	}
	return ""
}
