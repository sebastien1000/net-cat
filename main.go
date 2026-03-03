package main

import (
	"fmt"
	"os"
)

// main est le point d'entree du programme.
// Regles des arguments:
// - aucun argument: port 8989
// - un argument: port fourni
// - plus d'un argument: affiche l'usage puis quitte
func main() {
	var port string

	if len(os.Args) == 1 {
		port = "8989" // Port par defaut
	} else if len(os.Args) == 2 {
		port = os.Args[1]
	} else {
		fmt.Println("[USAGE]: ./TCPChat $port")
		return
	}

	fmt.Println("Listening on the port :" + port)
	startServer(port, 10) // Limite a 10 clients simultanes
}
