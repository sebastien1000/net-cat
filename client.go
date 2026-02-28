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

        if name == "" {
            fmt.Fprintln(conn, "Le nom ne peut pas être vide.")
            continue
        }

        namesMu.Lock()
        exists := false
        for _, n := range names {
            if n == name {
                exists = true
                break
            }
        }
        namesMu.Unlock()

        if exists {
            fmt.Fprintln(conn, "Ce nom existe déjà, veuillez en entrer un nouveau.")
            continue
        }

        namesMu.Lock()
        names = append(names, name)
        namesMu.Unlock()

        break
    }

    clientsMu.Lock()
    clients = append(clients, conn)
	addClientToRoom("general", conn)
    clientsMu.Unlock()

    historyMu.Lock()
    for _, msg := range history {
        fmt.Fprintln(conn, msg)
    }
    historyMu.Unlock()

    broadcast(conn, name + " a rejoint le chat...")

    for {
        message, err := reader.ReadString('\n')
        if err != nil {
            break
        }
        message = strings.TrimSpace(message)
        if message == "" {
            continue
        }

        if message == "/quit" {
            broadcast(conn, name + " a quitté le chat...")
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

            namesMu.Lock()
            exists := false
            for _, n := range names {
                if n == newName {
                    exists = true
                    break
                }
            }
            namesMu.Unlock()

            if exists {
                fmt.Fprintln(conn, "Ce nom existe déjà.")
                continue
            }

            namesMu.Lock()
            for i, n := range names {
                if n == name {
                    names[i] = newName
                    break
                }
            }
            namesMu.Unlock()

            oldName := name
            name = newName

            broadcast(conn, oldName + " s'appelle maintenant " + newName)
            continue
        }

        if message == "/users" {
            fmt.Fprintln(conn, "[USERS CONNECTÉS]:")

            namesMu.Lock()
            for _, n := range names {
                fmt.Fprintln(conn, "- "+n)
            }
            namesMu.Unlock()

            continue
        }
		if message == "/rooms" {
    		fmt.Fprintln(conn, "[SALONS DISPONIBLES]:")

    	for _, room := range rooms {
        	fmt.Fprintln(conn, "- "+room.Name)
    }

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

        broadcast(conn, "[" + time.Now().Format("02/01/2006 15:04") + "][" + name + "] " + message)
    }

    clientsMu.Lock()
    for i, c := range clients {
        if c == conn {
            clients = append(clients[:i], clients[i+1:]...)
            break
        }
    }
    clientsMu.Unlock()

    namesMu.Lock()
    for i, n := range names {
        if n == name {
            names = append(names[:i], names[i+1:]...)
            break
        }
    }
    namesMu.Unlock()

    conn.Close()
}
