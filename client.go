// client.go: gestion complete d'une session client.
// Ce fichier lit les commandes/messages d'un client et applique la logique de chat.
package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"time"
)

// handleClient gère toute la session d'un client connecté :
// affichage du logo, choix du pseudo, réception et traitement des messages.
// Cette fonction tourne dans sa propre goroutine (lancée depuis startServer).
func handleClient(conn net.Conn) {

	// ── Affichage du message de bienvenue et du logo ASCII Linux avec un timer de 150ms par ligne ──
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

	// ── Boucle de choix du pseudo ──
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
	// On retrouve le client par sa connexion et on lui assigne son pseudo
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
	// Le nouveau client reçoit tous les messages passés dès sa connexion
	historyMu.Lock()
	for _, msg := range history {
		fmt.Fprintln(conn, msg)
	}
	historyMu.Unlock()

	// Annoncer l'arrivée du client aux autres membres du salon
	
	broadcast(conn, " a rejoint le chat...")

	// ── Boucle principale de lecture des messages ──
	for {
		// retourner RoomName au lieu de GetClientRoom
		roomName := getClientRoom(conn)
		fmt.Fprintln(conn)
		fmt.Fprintf(conn, "%s@%s: ", name, roomName) // Prompt style "pseudo@salon"

		message, err := reader.ReadString('\n')
		if err != nil {
			fmt.Fprintln("Le message n'a pas pu être lu." + err)
			break // Déconnexion brutale ou fermeture de connexion
		}

		// Supprime les espaces en dehors de la string
		message = strings.TrimSpace(message)

		if message == "" {
			continue // Ignorer les messages vides, ne pas broadcaster
		}

		// /me <action> : message d'action style IRC (ex: "* Alice sourit")
		if strings.HasPrefix(message, "/me ") {
			action := strings.TrimPrefix(message, "/me ")
			broadcast(conn, "* "+name+" "+action)
			continue
		}

		// /quit : déconnexion propre avec notification aux autres
		if message == "/quit" {
			broadcast(conn, " a quitté le chat...")
			break
		}

		// /nick <nouveau_nom> : changer de pseudo en cours de session
		if strings.HasPrefix(message, "/nick ") {
			parts := strings.SplitN(message, " ", 2)
			if len(parts) < 2 
				fmt.Fprintln(conn, "Usage: /nick NouveauNom")
				continue
			
			newName := strings.TrimSpace(parts[1])

			if newName == "" {
				fmt.Fprintln(conn, "Le nom ne peut pas être vide.")
				continue
			}
			// On en était là Anthony, encore merci
			// Vérifier que c'est un nouveau pseudo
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

			// Mettre à jour le pseudo dans la liste des clients
			clientsMu.Lock()
			for i := range clients {
				if clients[i].Conn == conn {
					clients[i].Name = newName
					break
				}
			}
			clientsMu.Unlock()

			oldName := name
			name = newName // Mise à jour de la variable locale

			broadcast(conn, oldName+" s'appelle maintenant "+newName)
			LogEvent(oldName + " a changé son pseudo en " + newName)

			// Rafraîchir le prompt avec le nouveau pseudo
			roomName := getClientRoom(conn)
			fmt.Fprintf(conn, "\n%s@%s: ", name, roomName)
			continue
		}

		// /users → liste tous les clients connectés avec leur salon actuel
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

		// /rooms → liste tous les salons disponibles sur le serveur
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

		// /create <nom> → créer un nouveau salon de discussion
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

			// Vérification avec mutex pour éviter les race conditions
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
			continue
		}

		// /join <nom> → rejoindre un salon existant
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

			// Vérifier que le salon cible existe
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

			// Notifier l'ancien salon du départ, puis rejoindre le nouveau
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

		// /leave → retourner dans le salon "general" depuis n'importe quel salon
		if message == "/leave" {
			setClientRoom(conn, "general")
			fmt.Fprintln(conn, "Vous êtes revenu dans le salon general.")
			fmt.Fprintln(conn)
			continue
		}

		// /help → afficher toutes les commandes disponibles
		if message == "/help" {
			fmt.Fprintln(conn, "╔══════════════════════════════════════════╗")
			fmt.Fprintln(conn, "║         COMMANDES DISPONIBLES            ║")
			fmt.Fprintln(conn, "╠══════════════════════════════════════════╣")
			fmt.Fprintln(conn, "║ MESSAGES                                 ║")
			fmt.Fprintln(conn, "║  /me <action>       - Message d'action   ║")
			fmt.Fprintln(conn, "║  /msg <user> <msg>  - Message privé      ║")
			fmt.Fprintln(conn, "║  /quit              - Quitter le chat    ║")
			fmt.Fprintln(conn, "╠══════════════════════════════════════════╣")
			fmt.Fprintln(conn, "║ UTILISATEURS                             ║")
			fmt.Fprintln(conn, "║  /users             - Tous les connectés ║")
			fmt.Fprintln(conn, "║  /nick <nouveau>    - Changer de pseudo  ║")
			fmt.Fprintln(conn, "║  /whoami            - Qui suis-je ?      ║")
			fmt.Fprintln(conn, "╠══════════════════════════════════════════╣")
			fmt.Fprintln(conn, "║ SALONS                                   ║")
			fmt.Fprintln(conn, "║  /rooms             - Lister les salons  ║")
			fmt.Fprintln(conn, "║  /create <nom>      - Créer un salon     ║")
			fmt.Fprintln(conn, "║  /join <nom>        - Rejoindre un salon ║")
			fmt.Fprintln(conn, "║  /leave             - Retour au general  ║")
			fmt.Fprintln(conn, "║  /list              - Users du salon     ║")
			fmt.Fprintln(conn, "╚══════════════════════════════════════════╝")
			continue
		}

		// /msg <user> <message> → message privé (MP) à un utilisateur spécifique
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

			// Afficher le MP chez le destinataire et confirmer à l'expéditeur
			fmt.Fprintln(targetConn, "[MP de "+name+"] "+privateMsg)
			fmt.Fprintln(conn, "[MP à "+target+"] "+privateMsg)
			continue
		}

		// /whoami → afficher son propre pseudo et le salon actuel
		if message == "/whoami" {
			roomName := getClientRoom(conn)
			fmt.Fprintf(conn, "Vous êtes %s dans le salon %s.\n", name, roomName)
			fmt.Fprintln(conn)
			continue
		}

		// /list → liste uniquement les utilisateurs présents dans le salon actuel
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

		// Message normal → diffusion horodatée à tous les clients du même salon
		LogEvent(name + " a dit : " + message)
		broadcast(conn, message)
	}

	// ── Nettoyage à la déconnexion ──
	// Retirer le client de la liste globale pour libérer la place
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
