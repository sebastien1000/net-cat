package main

import (
    "flag"
    "fmt"
)

func main() {
    // Déclaration du flag -p
    port := flag.String("p", "8989", "Port d'écoute du serveur")
	verbose := flag.Bool("v", false, "Activer le mode verbose")

    // Analyse des flags
    flag.Parse()

    // Si trop d'arguments → erreur
    if flag.NArg() > 0 {
        fmt.Println("[USAGE]: ./TCPChat -p <port>")
        return
    }
	// ICI → on utilise verbose 
	SetVerbose(*verbose)
    // Lancer le serveur avec le port choisi
    startServer(*port)
}
