// client.go: gestion complete d'une session client.
// Ce fichier lit les commandes/messages d'un client et applique la logique de chat.
package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

// sendWelcome lit welcome_linux.txt et envoie chaque ligne avec 150 ms d'écart.

func sendWelcome(conn net.Conn) error {
	file, err := os.Open("welcome_linux.txt")
	if err != nil {
		return fmt.Errorf("Impossible d'ouvrir welcome_linux.txt: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fmt.Fprintln(conn, scanner.Text())
		time.Sleep(150 * time.Millisecond)
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("Erreur de lecture du fichier: %w", err)
	}

	return nil
}

// handleClient gère toute la session d'un client connecté :
// affichage du logo, choix du pseudo, réception et traitement des messages.
// Cette fonction tourne dans sa propre goroutine (lancée depuis startServer).
func handleClient(conn net.Conn) {
	defer conn.Close()

	err := sendWelcome(conn)
	if err != nil {
		fmt.Fprintln(conn, "Erreur lors de l'affichage du message de bienvenue.")
		fmt.Println(err)
		return
	}

	reader := bufio.NewReader(conn)
	var name string

	// Répète jusqu'à obtenir un pseudo non vide et non déjà utilisé
	for {
		fmt.Fprint(conn, "[ENTER YOUR NAME]: ")
		nameInput, _ := reader.ReadString('\n')
		name = strings.TrimSpace(nameInput)

		// Vérification du nom vide AVANT de se logger
		if name == "" {
			fmt.Fprintln(conn, "Le nom ne peut pas être vide.")
			continue
		}

		// Log uniquement si le nom est valide
		LogEvent(name + " a choisi son nom")

		// Vérifier si le pseudo est déjà pris par un autre client connecté
		clientsMu.Lock()
		exists := false
		for _, c := range clients {
			if c.Name == name {
				exists = true
				break
			}
		}
		clientsMu.Unlock()

		if exists {
			fmt.Fprintln(conn, "Ce nom existe déjà, veuillez en entrer un nouveau.")
			continue
		}

		break
	}

	fmt.Fprintln(conn, conn.RemoteAddr().String())

	// ── Enregistrement du pseudo dans la liste des clients ──
	clientsMu.Lock()
	for i := range clients {
		if clients[i].Conn == conn {
			clients[i].Name = name
			break
		}
	}
	LogEvent(name + " a rejoint le salon general")
	clientsMu.Unlock()

	// ── Envoi de l'historique des messages au nouveau client ──
	historyMu.Lock()
	for _, msg := range history {
		fmt.Fprintln(conn, msg)
	}
	historyMu.Unlock()

	// Annoncer l'arrivée du client aux autres membres du salon
	broadcast(conn, " a rejoint le chat...")

	// ── Boucle principale de lecture des messages ──
	for {
		roomName := getClientRoom(conn)
		fmt.Fprintln(conn)
		fmt.Fprintf(conn, "%s@%s: ", name, roomName)

		message, err := reader.ReadString('\n')
		if err != nil {
			fmt.Fprintln(conn, "Le message n'a pas pu etre lu.", err)
			break
		}

		message = strings.TrimSpace(message)

		if message == "" {
			continue
		}

		// /me <action>
		if strings.HasPrefix(message, "/me ") {
			action := strings.TrimPrefix(message, "/me ")
			broadcast(conn, "* "+name+" "+action)
			continue
		}

		// /quit
		if message == "/quit" {
			broadcast(conn, " a quitté le chat...")
			break
		}

		// /nick <nouveau_nom>
		if strings.HasPrefix(message, "/nick ") {
			parts := strings.SplitN(message, " ", 2)
			if len(parts) < 2 {
				fmt.Fprintln(conn, "Usage: /nick NouveauNom")
				continue
			}

			newName := strings.TrimSpace(parts[1])

			if newName == "" {
				fmt.Fprintln(conn, "Le nom ne peut pas être vide.")
				continue
			}

			clientsMu.Lock()
			exists := false
			for _, c := range clients {
				if c.Name == newName {
					exists = true
					break
				}
			}
			clientsMu.Unlock()

			if exists {
				fmt.Fprintln(conn, "Ce nom existe déjà.")
				continue
			}

			clientsMu.Lock()
			for i := range clients {
				if clients[i].Conn == conn {
					clients[i].Name = newName
					break
				}
			}
			clientsMu.Unlock()

			oldName := name
			name = newName

			fmt.Fprintf(conn, "Votre nom est désormais %s\n", newName)

			broadcast(conn, oldName+" s'appelle maintenant "+newName)
			LogEvent(oldName + " a changé son pseudo en " + newName)

			roomName := getClientRoom(conn)
			fmt.Fprintf(conn, "\n%s@%s: ", name, roomName)
			continue
		}

		// /users
		if message == "/users" {
			fmt.Fprintln(conn, "[USERS CONNECTÉS]:")
			fmt.Fprintln(conn)
			clientsMu.Lock()
			for _, c := range clients {
				fmt.Fprintf(conn, "- %s (%s)\n", c.Name, c.Room)
			}
			clientsMu.Unlock()
			continue
		}

		// /rooms
		if message == "/rooms" {
			fmt.Fprintln(conn, "[SALONS DISPONIBLES]:")
			fmt.Fprintln(conn)
			roomsMu.Lock()
			for _, room := range rooms {
				fmt.Fprintln(conn, "- "+room.Name)
			}
			roomsMu.Unlock()
			continue
		}

		// /create <nom>
		if strings.HasPrefix(message, "/create ") {
			parts := strings.SplitN(message, " ", 2)
			if len(parts) < 2 {
				fmt.Fprintln(conn, "Usage: /create <nom_du_salon>")
				continue
			}
			roomName := strings.TrimSpace(parts[1])
			if roomName == "" {
				fmt.Fprintln(conn, "Le nom du salon ne peut pas être vide.")
				continue
			}

			roomsMu.Lock()
			exists := false
			for _, room := range rooms {
				if room.Name == roomName {
					exists = true
					break
				}
			}
			if exists {
				roomsMu.Unlock()
				fmt.Fprintln(conn, "Un salon avec ce nom existe déjà.")
				continue
			}
			rooms = append(rooms, Room{Name: roomName})
			roomsMu.Unlock()

			fmt.Fprintln(conn, "Salon créé :", roomName)
			fmt.Fprintln(conn)
			LogEvent(name + " a créé la room " + roomName)

			continue
		}

		// /join <nom>
		if strings.HasPrefix(message, "/join ") {
			parts := strings.SplitN(message, " ", 2)
			if len(parts) < 2 {
				fmt.Fprintln(conn, "Usage: /join <nom_du_salon>")
				continue
			}
			roomName := strings.TrimSpace(parts[1])
			if roomName == "" {
				fmt.Fprintln(conn, "Le nom du salon ne peut pas être vide.")
				continue
			}

			roomsMu.Lock()
			exists := false
			for _, room := range rooms {
				if room.Name == roomName {
					exists = true
					break
				}
			}
			roomsMu.Unlock()

			if !exists {
				fmt.Fprintln(conn, "Ce salon n'existe pas.")
				continue
			}

			oldRoomName := getClientRoom(conn)
			broadcast(conn, " a quitté le salon "+oldRoomName)
			LogEvent(name + " a quitté le salon " + oldRoomName)

			setClientRoom(conn, roomName)
			broadcast(conn, " a rejoint le salon "+roomName)
			LogEvent(name + " a rejoint le salon " + roomName)

			fmt.Fprintln(conn, "Vous avez rejoint le salon :", roomName)
			fmt.Fprintln(conn)
			continue
		}

		// /leave
		if message == "/leave" {
			setClientRoom(conn, "general")
			fmt.Fprintln(conn, "Vous êtes revenu dans le salon general.")
			fmt.Fprintln(conn)

			broadcast(conn, " est parti dans le salon general ")
			LogEvent(name + " est parti dans le salon general ")
			continue
		}

		// /help
		if message == "/help" {
			file, err := os.Open("help.txt")
			if err != nil {
				fmt.Fprintln(conn, "Impossible d'ouvrir help.txt")
				continue
			}

			scanner := bufio.NewScanner(file)
			for scanner.Scan() {
				ligne := scanner.Text()
				fmt.Fprintln(conn, ligne)
			}
			file.Close()

			if err := scanner.Err(); err != nil {
				fmt.Fprintln(conn, "Erreur de lecture de help.txt")
			}
			continue
		}

		// /msg ou /mp
		if strings.HasPrefix(message, "/msg ") || strings.HasPrefix(message, "/mp ") {
			parts := strings.SplitN(message, " ", 3)
			if len(parts) < 3 {
				fmt.Fprintln(conn, "Usage: /mp <user> <message>")
				continue
			}
			target := parts[1]
			privateMsg := parts[2]

			targetConn := getConnByName(target)
			if targetConn == nil {
				fmt.Fprintln(conn, "Utilisateur introuvable :", target)
				continue
			}

			timestamp := time.Now().Format("2006-01-02 15:04:05")
			fmt.Fprintf(targetConn, "[%s] MP DE [%s]  : %s\n", timestamp, name, privateMsg)
			fmt.Fprintf(conn, "[%s] MP A [%s]  : %s\n", timestamp, target, privateMsg)
			continue
		}

		// /list
		if message == "/list" {
			roomName := getClientRoom(conn)
			count := GetNumberClient(roomName)
			if count == 1 {
				fmt.Fprintf(conn, "[Vous êtes seul connecté dans %s]:\n", roomName)
			} else {
				fmt.Fprintf(conn, "[USERS DANS %s]:\n", roomName)
			}

			fmt.Fprintln(conn)
			clientsMu.Lock()
			for _, c := range clients {
				if c.Room == roomName {
					fmt.Fprintf(conn, "- %s\n", c.Name)
				}
			}
			clientsMu.Unlock()
			fmt.Fprintln(conn)
			continue
		}

		// Message normal
		LogEvent(name + " a dit : " + message)
		broadcast(conn, message)
	}

	// ── Nettoyage à la déconnexion ──
	clientsMu.Lock()
	for i, c := range clients {
		if c.Conn == conn {
			clients = append(clients[:i], clients[i+1:]...)
			break
		}
	}
	clientsMu.Unlock()

	LogEvent(name + " s'est déconnecté")
}
