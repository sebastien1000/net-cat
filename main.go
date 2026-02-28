package main

import (
    "fmt"
    "os"
)

func main() {
    if len(os.Args) > 2 {
        fmt.Println("[USAGE]: ./TCPChat $port")
        return
    }

    port := "8989"

    if len(os.Args) == 2 {
        port = os.Args[1]
    }

    startServer(port)
}
