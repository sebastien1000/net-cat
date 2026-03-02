package main

import (
	"fmt"
	"net"
	"time"
)

func broadcast(sender net.Conn, message string) {
	senderRoom := getClientRoom(sender)
	senderName := getNameByConn(sender)

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	formatted := "[" + timestamp + "][" + senderName + "]:" + message

	historyMu.Lock()
	history = append(history, formatted)
	historyMu.Unlock()

	clientsMu.Lock()
	defer clientsMu.Unlock()

	for _, c := range clients {
		if c.Conn != sender && c.Room == senderRoom {
			fmt.Fprintln(c.Conn, formatted)
		}
	}
}
