// utils.go: fonctions utilitaires de diffusion des messages.
// Ce fichier centralise le broadcast horodate vers les membres d'un meme salon.
package main

import (
	"fmt"
	"net"
	"time"
)

// broadcast envoie un message à tous les clients du même salon que l'expéditeur,
// sauf à l'expéditeur lui-même. Le message est horodaté et sauvegardé dans l'historique.
func broadcast(sender net.Conn, message string) {
	senderRoom := getClientRoom(sender)
	senderName := getNameByConn(sender)

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	formatted := "[" + timestamp + "][" + senderName + "]:" + message

	// Ajouter le message à l'historique global
	historyMu.Lock()
	history = append(history, formatted)
	historyMu.Unlock()

	// Envoyer le message à tous les clients du même salon
	clientsMu.Lock()
	defer clientsMu.Unlock()

	//doublon MP
	for _, c := range clients {
		if c.Conn != sender && c.Room == senderRoom {
			fmt.Fprintln(c.Conn, formatted)
		}
	}
}
