package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"time"
)

func handleClient(conn net.Conn) {
	fmt.Fprintln(conn, "Bienvenue sur TCP-Chat!")
	time.Sleep(150 * time.Millisecond)
	fmt.Fprintln(conn, "         _nnnn_")
	time.Sleep(150 * time.Millisecond)
	fmt.Fprintln(conn, "        dGGGGMMb")
	time.Sleep(150 * time.Millisecond)
	fmt.Fprintln(conn, "       @p~qp~~qMb")
	time.Sleep(150 * time.Millisecond)
	fmt.Fprintln(conn, "       M|@||@) M|")
	time.Sleep(150 * time.Millisecond)
	fmt.Fprintln(conn, "       @,----.JM|")
	time.Sleep(150 * time.Millisecond)
	fmt.Fprintln(conn, "      JS^\\__/  qKL")
	time.Sleep(150 * time.Millisecond)
	fmt.Fprintln(conn, "     dZP        qKRb")
	time.Sleep(150 * time.Millisecond)
	fmt.Fprintln(conn, "    dZP          qKKb")
	time.Sleep(150 * time.Millisecond)
	fmt.Fprintln(conn, "   fZP            SMMb")
	time.Sleep(150 * time.Millisecond)
	fmt.Fprintln(conn, "   HZM            MMMM")
	time.Sleep(150 * time.Millisecond)
	fmt.Fprintln(conn, "   FqM            MMMM")
	time.Sleep(150 * time.Millisecond)
	fmt.Fprintln(conn, " __| \".        |\\dS\"qML")
	time.Sleep(150 * time.Millisecond)
	fmt.Fprintln(conn, " |    `.       | `' \\Zq")
	time.Sleep(150 * time.Millisecond)
	fmt.Fprintln(conn, "_)      \\.___.,|     .'")
	time.Sleep(150 * time.Millisecond)
	fmt.Fprintln(conn, "\\____   )MMMMMP|   .'")
	time.Sleep(150 * time.Millisecond)
	fmt.Fprintln(conn, "     `-'       `--'")

	reader := bufio.NewReader(conn)

	var name string

	for {
		fmt.Fprint(conn, "[ENTER YOUR NAME]: ")
		nameInput, _ := reader.ReadString('\n')
		name = strings.TrimSpace(nameInput)

		LogEvent(name + " a choisi son nom")

		if name == "" {
			fmt.Fprintln(conn, "Le nom ne peut pas être vide.")
			continue
		}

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

	// clientsMu.Lock()

	// clients = append(clients, Client{
	// 	Conn: conn,
	// 	Name: name,
	// 	Room: "general",
	// })

	// LogEvent(name + " a rejoint le salon general")

	// clientsMu.Unlock()
	clientsMu.Lock()
	for i := range clients {
		if clients[i].Conn == conn {
			clients[i].Name = name
			break
		}
	}
	LogEvent(name + " a rejoint le salon general")
	clientsMu.Unlock()

	historyMu.Lock()
	for _, msg := range history {
		fmt.Fprintln(conn, msg)
	}
	historyMu.Unlock()

	broadcast(conn, name+" a rejoint le chat...")

	for {
		roomName := getClientRoom(conn)
		fmt.Fprintln(conn)
		fmt.Fprintf(conn, "%s@%s: ", name, roomName)

		message, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		message = strings.TrimSpace(message)
		if message == "" {
			continue
		}
		if strings.HasPrefix(message, "/me ") {
			action := strings.TrimPrefix(message, "/me ")
			broadcast(conn, "* "+name+" "+action)
			continue
		}

		if message == "/quit" {
			broadcast(conn, name+" a quitté le chat...")
			break
		}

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

			broadcast(conn, oldName+" s'appelle maintenant "+newName)

			LogEvent(oldName + " a changé son pseudo en " + newName)

			roomName := getClientRoom(conn)

			fmt.Fprintf(conn, "\n%s@%s: ", name, roomName)

			continue
		}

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

			// Vérifier si le salon existe déjà
			exists := false
			for _, room := range rooms {
				if room.Name == roomName {
					exists = true
					break
				}
			}

			if exists {
				fmt.Fprintln(conn, "Un salon avec ce nom existe déjà.")
				continue
			}

			// Créer le salon
			roomsMu.Lock()
			rooms = append(rooms, Room{Name: roomName})
			roomsMu.Unlock()
			fmt.Fprintln(conn, "Salon créé :", roomName)
			fmt.Fprintln(conn)

			continue
		}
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

			// Vérifier si le salon existe
			exists := false
			roomsMu.Lock()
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
			broadcast(conn, name+" a quitté le salon "+oldRoomName)
			LogEvent(name + " a quitté le salon " + oldRoomName)

			setClientRoom(conn, roomName)
			broadcast(conn, name+" a rejoint le salon "+roomName)
			LogEvent(name + " a rejoint le salon " + roomName)

			fmt.Fprintln(conn, "Vous avez rejoint le salon :", roomName)
			fmt.Fprintln(conn)

			continue
		}
		if message == "/leave" {
			setClientRoom(conn, "general")

			fmt.Fprintln(conn, "Vous êtes revenu dans le salon general.")
			fmt.Fprintln(conn)

			continue
		}

		if message == "/help" {
			fmt.Fprintln(conn, "Commandes disponibles :")
			fmt.Fprintln(conn, "/users - Liste des utilisateurs connectés")
			fmt.Fprintln(conn, "/nick <nouveau_nom> - Changer de pseudo")
			fmt.Fprintln(conn, "/quit - Quitter le chat")
			fmt.Fprintln(conn, "/help - Afficher cette aide")
			continue
		}

		if strings.HasPrefix(message, "/msg ") {
			parts := strings.SplitN(message, " ", 3)
			if len(parts) < 3 {
				fmt.Fprintln(conn, "Usage: /msg <user> <message>")
				continue
			}

			target := parts[1]
			privateMsg := parts[2]

			targetConn := getConnByName(target)
			if targetConn == nil {
				fmt.Fprintln(conn, "Utilisateur introuvable :", target)
				continue
			}

			fmt.Fprintln(targetConn, "[MP de "+name+"] "+privateMsg)
			fmt.Fprintln(conn, "[MP à "+target+"] "+privateMsg)

			continue
		}

		if message == "/whoami" {
			roomName := getClientRoom(conn)

			fmt.Fprintf(conn, "Vous êtes %s dans le salon %s.\n", name, roomName)
			fmt.Fprintln(conn)
			continue
		}
		if message == "/list" {
			roomName := getClientRoom(conn)

			fmt.Fprintf(conn, "[USERS DANS %s]:\n", roomName)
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
		LogEvent(name + " a dit : " + message)
		broadcast(conn, message)

	}

	clientsMu.Lock()
	for i, c := range clients {
		if c.Conn == conn {
			clients = append(clients[:i], clients[i+1:]...)
			break
		}
	}
	clientsMu.Unlock()

	LogEvent(name + " s'est déconnecté")

	conn.Close()
}
