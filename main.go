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

    // Analyse des flags (une seule fois)
    flag.Parse()

	if *logfile != "" {
    InitLogFile(*logfile)
}

    // Si trop d'arguments → erreur
    if flag.NArg() > 0 {
        fmt.Println("[USAGE]: ./TCPChat -p <port>")
        return
    }

    // Appliquer les flags
    SetVerbose(*verbose)
    showTimestamps = *timestampsFlag

    // Lancer le serveur
    startServer(*port)
}
