package main

import (
	"fmt"
	"os"
)

// Point d'entrée du programme.
// Vérifie les arguments : aucun argument → port par défaut 8989,
// un argument → port personnalisé, sinon affiche l'usage.
func main() {
	var port string

	if len(os.Args) == 1 {
		port = "8989" // Port par défaut
	} else if len(os.Args) == 2 {
		port = os.Args[1]
	} else {
		fmt.Println("[USAGE]: ./TCPChat $port")
		return
	}

	fmt.Println("Listening on the port :" + port)
	startServer(port, 10) // Limite à 10 clients simultanés
}