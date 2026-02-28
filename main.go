package main

import (
	"flag"
	"fmt"
)

var showTimestamps = true

func main() {
	// Déclaration des flags
	port := flag.String("p", "8989", "Port d'écoute du serveur")
	verbose := flag.Bool("v", false, "Activer le mode verbose")
	timestampsFlag := flag.Bool("timestamps", true, "Enable or disable timestamps")
	logfile := flag.String("logfile", "", "Write verbose logs to a file")
	maxClients := flag.Int("maxclients", 10, "Maximum number of simultaneous clients")

	// Analyse des flags
	flag.Parse()

	// Si trop d'arguments → erreur
	if flag.NArg() > 0 {
		fmt.Println("[USAGE]: ./TCPChat -p <port>")
		return
	}

	// Appliquer les flags
	SetVerbose(*verbose)
	showTimestamps = *timestampsFlag

	// Initialiser le fichier de log si demandé
	if *logfile != "" {
		InitLogFile(*logfile)
		LogEvent("Fichier de logs initialisé : " + *logfile)
	}

	LogEvent("Démarrage du serveur sur le port " + *port)
	LogEvent(fmt.Sprintf("Limite de clients : %d", *maxClients))

	// Lancer le serveur
	startServer(*port, *maxClients)
}
