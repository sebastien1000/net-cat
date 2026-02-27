package main

import (
	"fmt"
	"net"
	"os"
)

var clients []net.Conn

func main() {
	port := "8989"

	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		fmt.Println("Erreur:", err)
		os.Exit(1)
	}
	defer listener.Close()

	fmt.Println("Listening on the port :" + port)

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Erreur connexion:", err)
			continue
		}
		fmt.Println("Nouveau client connecté!", conn.RemoteAddr())
		handleClient(conn)
	}
}
