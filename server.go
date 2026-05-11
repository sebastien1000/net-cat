// server.go: structures globales, etat partage et demarrage du serveur TCP.
// Ce fichier gere les connexions entrantes, la configuration des salons et la journalisation.
package main

import (
	"fmt"
	"net"
	"os"
	"sync"
	"time"
)

// Client représente un utilisateur connecté au chat.
type Client struct {
	Conn net.Conn // Connexion TCP du client
	Name string   // Pseudo choisi par le client
	Room string   // Salon actuel du client
}

// Room représente un salon de discussion.
type Room struct {
	Name string
}

var (
	clients   []Client   // Liste de tous les clients connectés
	clientsMu sync.Mutex // Mutex pour protéger l'accès concurrent à clients

	history   []string   // Historique global des messages
	historyMu sync.Mutex // Mutex pour protéger l'accès concurrent à history

	rooms   []Room     // Liste des salons disponibles
	roomsMu sync.Mutex // Mutex pour protéger l'accès concurrent à rooms

	verboseMode   bool     // Si true, affiche les logs dans le terminal
	logFileHandle *os.File // Fichier de log ouvert
)

// SetVerbose active ou désactive l'affichage des logs en console.
func SetVerbose(v bool) {
	verboseMode = v
}

// InitLogFile ouvre (ou crée) un fichier de log à l'emplacement donné.
// Tous les événements seront écrits dans ce fichier.
func InitLogFile(path string) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		fmt.Println("Erreur ouverture fichier log :", err)
		return
	}
	logFileHandle = f
	LogEvent("Fichier de log initialisé : " + path)
}

// LogEvent enregistre un événement horodaté dans le fichier de log
// et l'affiche en console si le mode verbose est activé.
func LogEvent(msg string) {
	timestamp := time.Now().Format("02/01/2006 15:04:05")
	line := "[" + timestamp + "] " + msg

	
	fmt.Println(line)

	if logFileHandle != nil {
		logFileHandle.WriteString(line + "\n")
	}
}

// startServer démarre le serveur TCP sur le port donné.
// maxClients définit le nombre maximum de connexions simultanées autorisées.
// Chaque client accepté est géré dans une goroutine dédiée.
func startServer(port string, maxClients int) {
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		LogEvent("Erreur écoute : " + err.Error())
		os.Exit(1)
	}
	defer listener.Close()

	LogEvent("Serveur en écoute sur le port " + port)

	// Création du salon par défaut
	rooms = append(rooms, Room{Name: "general"})

	for {
		conn, err := listener.Accept()
		if err != nil {
			LogEvent("Erreur accept : " + err.Error())
			continue
		}

		// Refuser la connexion si le serveur est plein
		clientsMu.Lock()
		if len(clients) >= maxClients {
			clientsMu.Unlock()
			fmt.Fprintln(conn, "Le serveur est saturé. Veuillez réessayer plus tard.")
			LogEvent("Connexion refusée (serveur plein) : " + conn.RemoteAddr().String())
			conn.Close()
			continue
		}
		// Ajouter le client avec un nom vide (sera défini dans handleClient)
		clients = append(clients, Client{Conn: conn, Name: "", Room: "general"})
		clientsMu.Unlock()

		LogEvent("Nouveau client connecté : " + conn.RemoteAddr().String())

		go handleClient(conn) // Gestion du client en parallèle
	}
}

// setClientRoom change le salon d'un client identifié par sa connexion.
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


func GetNumberClient( roomName string) int {
	clientsMu.Lock()
	defer clientsMu.Unlock()

	count := 0

	for _, c := range clients {
		if c.Room == roomName {
			count++
		}
	}
	return count
}

// getClientRoom retourne le salon actuel d'un client.
// Retourne "general" si le client est introuvable.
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

// getConnByName retourne la connexion d'un client à partir de son pseudo.
// Retourne nil si le pseudo n'existe pas.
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

// getNameByConn retourne le pseudo d'un client à partir de sa connexion.
// Retourne une chaîne vide si introuvable.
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
