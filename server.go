package main

import (
	"fmt"
	"net"
	"os"
	"sync"
	"time"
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

	rooms []Room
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
		clientsMu.Unlock()

		LogEvent("Nouveau client connecté : " + conn.RemoteAddr().String())

		go handleClient(conn)
	}
}
func addClientToRoom(roomName string, conn net.Conn) {
    roomsMu.Lock()
    defer roomsMu.Unlock()

    for i := range rooms {
        if rooms[i].Name == roomName {
            rooms[i].Clients = append(rooms[i].Clients, conn)
            return
        }
    }
}
func removeClientFromRoom(conn net.Conn) {
    roomsMu.Lock()
    defer roomsMu.Unlock()

    for i := range rooms {
        for j, c := range rooms[i].Clients {
            if c == conn {
                rooms[i].Clients = append(rooms[i].Clients[:j], rooms[i].Clients[j+1:]...)
                return
            }
        }
    }
}
func getRoomOfClient(conn net.Conn) *Room {
    roomsMu.Lock()
    defer roomsMu.Unlock()

    for i := range rooms {
        for _, c := range rooms[i].Clients {
            if c == conn {
                return &rooms[i]
            }
        }
    }
    return nil
}
func getConnByName(name string) net.Conn {
    namesMu.Lock()
    clientsMu.Lock()
    defer namesMu.Unlock()
    defer clientsMu.Unlock()

    for i, n := range names {
        if n == name {
            return clients[i]
        }
    }
    return nil
}
func getNameByConn(conn net.Conn) string {
    clientsMu.Lock()
    namesMu.Lock()
    defer clientsMu.Unlock()
    defer namesMu.Unlock()

    for i, c := range clients {
        if c == conn {
            return names[i]
        }
    }
    return ""
}
