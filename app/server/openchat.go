package main

import (
	"bufio"
	"fmt"
	"strings"
	"time"
	"net"
)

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
}
