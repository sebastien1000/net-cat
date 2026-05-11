package main

import (
	"bufio"
	"net"
	"strings"
	"testing"
	"time"
)

func resetTestState() {
	clientsMu.Lock()
	clients = nil
	clientsMu.Unlock()

	historyMu.Lock()
	history = nil
	historyMu.Unlock()

	roomsMu.Lock()
	rooms = nil
	roomsMu.Unlock()
}

// ─────────────────────
//     TESTS SERVEUR
// ─────────────────────

// Vérifie que le serveur démarre et accepte une connexion
func TestServerStarts(t *testing.T) {
	go startServer("9001", 10)
	time.Sleep(200 * time.Millisecond)

	conn, err := net.Dial("tcp", "localhost:9001")
	if err != nil {
		t.Fatal("Le serveur n'a pas démarré :", err)
	}
	defer conn.Close()
}

// Vérifie que le serveur refuse une connexion au-delà du maximum autorisé
func TestMaxConnections(t *testing.T) {
	go startServer("9002", 2)
	time.Sleep(200 * time.Millisecond)

	conn1, _ := net.Dial("tcp", "localhost:9002")
	defer conn1.Close()

	conn2, _ := net.Dial("tcp", "localhost:9002")
	defer conn2.Close()

	time.Sleep(100 * time.Millisecond)

	conn3, err := net.Dial("tcp", "localhost:9002")
	if err != nil {
		t.Fatal("Connexion TCP échouée :", err)
	}
	defer conn3.Close()

	// Le serveur doit envoyer un message de refus
	buf := make([]byte, 256)
	conn3.SetReadDeadline(time.Now().Add(1 * time.Second))
	n, _ := conn3.Read(buf)
	response := string(buf[:n])

	if response == "" {
		t.Error("Le serveur aurait dû envoyer un message de refus")
	}
}

// ─────────────────────────────────────────────
// TESTS BROADCAST
// ─────────────────────────────────────────────

// Vérifie qu'un message envoyé par client 1 est bien reçu par client 2
func TestBroadcastMessage(t *testing.T) {
	go startServer("9003", 10)
	time.Sleep(200 * time.Millisecond)

	conn1, err := net.Dial("tcp", "localhost:9003")
	if err != nil {
		t.Fatal("Connexion client 1 échouée :", err)
	}
	defer conn1.Close()

	conn2, err := net.Dial("tcp", "localhost:9003")
	if err != nil {
		t.Fatal("Connexion client 2 échouée :", err)
	}
	defer conn2.Close()

	// Les deux clients envoient leur nom
	time.Sleep(3 * time.Second)
	conn1.Write([]byte("Sebastien\n"))
	time.Sleep(200 * time.Millisecond)
	conn2.Write([]byte("Lee\n"))

	// Client 1 envoie un message
	time.Sleep(3 * time.Second)
	conn1.Write([]byte("Hello world!\n"))
	time.Sleep(3 * time.Second)

	// Client 2 doit recevoir ce message
	conn2.SetReadDeadline(time.Now().Add(1 * time.Second))
	reader := bufio.NewReader(conn2)
	received := ""
	for {
		line, err := reader.ReadString('\n')
		received += line
		if err != nil || strings.Contains(received, "Hello world!") {
			break
		}
	}

	if !strings.Contains(received, "Hello world!") {
		t.Error("Le client 2 n'a pas reçu le message de client 1")
	}
}

// Vérifie qu'un message vide n'est pas diffusé aux autres clients
func TestEmptyMessageNotBroadcast(t *testing.T) {
	go startServer("9004", 10)
	time.Sleep(200 * time.Millisecond)

	conn1, _ := net.Dial("tcp", "localhost:9004")
	defer conn1.Close()

	conn2, _ := net.Dial("tcp", "localhost:9004")
	defer conn2.Close()

	time.Sleep(3 * time.Second)
	conn1.Write([]byte("Sebastien\n"))
	time.Sleep(200 * time.Millisecond)
	conn2.Write([]byte("Lee\n"))

	// Client 1 envoie un message vide
	time.Sleep(3 * time.Second)
	conn1.Write([]byte("\n"))

	// Client 2 ne doit rien recevoir
	conn2.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
	buf := make([]byte, 256)
	n, _ := conn2.Read(buf)
	response := strings.TrimSpace(string(buf[:n]))

	if response != "" {
		t.Error("Un message vide ne devrait pas être diffusé, reçu :", response)
	}
}

// ────────────────────────
//      TESTS CLIENT
// ────────────────────────

// Vérifie qu'un nom vide est refusé par le serveur
func TestEmptyNameRefused(t *testing.T) {
	go startServer("9005", 10)
	time.Sleep(200 * time.Millisecond)

	conn, err := net.Dial("tcp", "localhost:9005")
	if err != nil {
		t.Fatal("Connexion échouée :", err)
	}
	defer conn.Close()

	// On envoie un nom vide
	time.Sleep(3 * time.Second)
	conn.Write([]byte("\n"))

	// Le serveur doit répondre que le nom est invalide
	conn.SetReadDeadline(time.Now().Add(1 * time.Second))
	buf := make([]byte, 512)
	n, _ := conn.Read(buf)
	response := string(buf[:n])

	if !strings.Contains(response, "vide") && !strings.Contains(response, "empty") {
		t.Error("Le serveur aurait dû refuser le nom vide, reçu :", response)
	}
}

// Vérifie que deux clients ne peuvent pas avoir le même nom
func TestDuplicateNameRefused(t *testing.T) {
	go startServer("9006", 10)
	time.Sleep(200 * time.Millisecond)

	conn1, _ := net.Dial("tcp", "localhost:9006")
	defer conn1.Close()

	conn2, _ := net.Dial("tcp", "localhost:9006")
	defer conn2.Close()

	// Client 1 prend le nom "Sebastien"
	time.Sleep(3 * time.Second)
	conn1.Write([]byte("Sebastien\n"))

	// Client 2 essaie le même nom
	time.Sleep(200 * time.Millisecond)
	conn2.Write([]byte("Sebastien\n"))

	// Le serveur doit refuser le doublon
	conn2.SetReadDeadline(time.Now().Add(1 * time.Second))
	buf := make([]byte, 512)
	n, _ := conn2.Read(buf)
	response := string(buf[:n])

	if !strings.Contains(response, "existe") && !strings.Contains(response, "exist") {
		t.Error("Le serveur aurait dû refuser le nom en doublon, reçu :", response)
	}
}

func TestSetClientRoomUpdatesExistingClient(t *testing.T) {
	resetTestState()

	connA, connB := net.Pipe()
	defer connA.Close()
	defer connB.Close()

	clients = []Client{{Conn: connA, Name: "alice", Room: "general"}}

	setClientRoom(connA, "golang")

	if room := getClientRoom(connA); room != "golang" {
		t.Fatalf("salon attendu %q, obtenu %q", "golang", room)
	}
}

func TestGetNumberClientCountsPerRoom(t *testing.T) {
	resetTestState()

	conn1, peer1 := net.Pipe()
	conn2, peer2 := net.Pipe()
	conn3, peer3 := net.Pipe()
	defer conn1.Close()
	defer peer1.Close()
	defer conn2.Close()
	defer peer2.Close()
	defer conn3.Close()
	defer peer3.Close()

	clients = []Client{
		{Conn: conn1, Name: "alice", Room: "general"},
		{Conn: conn2, Name: "bob", Room: "general"},
		{Conn: conn3, Name: "carol", Room: "games"},
	}

	if got := GetNumberClient("general"); got != 2 {
		t.Fatalf("nombre attendu pour general: 2, obtenu %d", got)
	}

	if got := GetNumberClient("games"); got != 1 {
		t.Fatalf("nombre attendu pour games: 1, obtenu %d", got)
	}
}

func TestGetConnAndNameByClientIdentity(t *testing.T) {
	resetTestState()

	conn1, peer1 := net.Pipe()
	conn2, peer2 := net.Pipe()
	defer conn1.Close()
	defer peer1.Close()
	defer conn2.Close()
	defer peer2.Close()

	clients = []Client{
		{Conn: conn1, Name: "alice", Room: "general"},
		{Conn: conn2, Name: "bob", Room: "games"},
	}

	if got := getConnByName("bob"); got != conn2 {
		t.Fatal("getConnByName n'a pas retourné la bonne connexion")
	}

	if got := getNameByConn(conn1); got != "alice" {
		t.Fatalf("nom attendu %q, obtenu %q", "alice", got)
	}
}

func TestBroadcastSendsOnlyToClientsInSameRoom(t *testing.T) {
	resetTestState()

	sender, senderPeer := net.Pipe()
	receiver, receiverPeer := net.Pipe()
	otherRoom, otherRoomPeer := net.Pipe()
	defer sender.Close()
	defer senderPeer.Close()
	defer receiver.Close()
	defer receiverPeer.Close()
	defer otherRoom.Close()
	defer otherRoomPeer.Close()

	clients = []Client{
		{Conn: sender, Name: "alice", Room: "general"},
		{Conn: receiver, Name: "bob", Room: "general"},
		{Conn: otherRoom, Name: "carol", Room: "games"},
	}

	receivedSameRoom := make(chan string, 1)
	receivedOtherRoom := make(chan string, 1)

	go func() {
		buf := make([]byte, 256)
		receiverPeer.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
		n, err := receiverPeer.Read(buf)
		if err != nil {
			receivedSameRoom <- ""
			return
		}
		receivedSameRoom <- string(buf[:n])
	}()

	go func() {
		buf := make([]byte, 256)
		otherRoomPeer.SetReadDeadline(time.Now().Add(300 * time.Millisecond))
		n, err := otherRoomPeer.Read(buf)
		if err != nil {
			receivedOtherRoom <- ""
			return
		}
		receivedOtherRoom <- string(buf[:n])
	}()

	broadcast(sender, "hello team")

	if got := <-receivedSameRoom; !strings.Contains(got, "[alice]:hello team") {
		t.Fatalf("le client du meme salon n'a pas reçu le bon message: %q", got)
	}

	if got := <-receivedOtherRoom; got != "" {
		t.Fatalf("un client d'un autre salon ne doit rien recevoir, obtenu %q", got)
	}

	if len(history) != 1 || !strings.Contains(history[0], "[alice]:hello team") {
		t.Fatalf("historique inattendu après broadcast: %#v", history)
	}
}
