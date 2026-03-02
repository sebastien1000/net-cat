package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

var clients []net.Conn

func broadcast(message string) {
	for _, client := range clients {
		fmt.Fprintln(client, message)
	}
}

func handleClient(conn net.Conn) {
	fmt.Fprintln(conn, "Welcome to TCP-Chat!")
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
	fmt.Fprintln(conn, "_)      \\.___.，|     .'")
	time.Sleep(150 * time.Millisecond)
	fmt.Fprintln(conn, "\\____   )MMMMMP|   .'")
	time.Sleep(150 * time.Millisecond)
	fmt.Fprintln(conn, "     `-'       `--'")
	time.Sleep(150 * time.Millisecond)
	fmt.Fprint(conn, "[ENTER YOUR NAME]: ")

	reader := bufio.NewReader(conn)
	name, _ := reader.ReadString('\n')
	fmt.Println("Le client s'appelle :", name)
	name = strings.TrimSpace(name)
	clients = append(clients, conn)
	broadcast(name + " a rejoint le chat...")

	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		message = strings.TrimSpace(message)
		if message == "" {
			continue
		}
		broadcast("[" + time.Now().Format("2006-01-02 15:04:05") + "][" + name + "]:" + message)
	}
	broadcast(name + " a quitté le chat...")
}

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
		go handleClient(conn)
	}
}
