package main

import (
	"bufio"
	"net"
	"strings"
	"testing"
	"time"
)

// ─────────────────────────────────────────────
// TESTS SERVEUR
// ─────────────────────────────────────────────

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
	time.Sleep(300 * time.Millisecond)
	conn1.Write([]byte("Sebastien\n"))
	time.Sleep(200 * time.Millisecond)
	conn2.Write([]byte("Lee\n"))

	// Client 1 envoie un message
	time.Sleep(300 * time.Millisecond)
	conn1.Write([]byte("Hello world!\n"))
	time.Sleep(300 * time.Millisecond)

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

	time.Sleep(300 * time.Millisecond)
	conn1.Write([]byte("Sebastien\n"))
	time.Sleep(200 * time.Millisecond)
	conn2.Write([]byte("Lee\n"))

	// Client 1 envoie un message vide
	time.Sleep(300 * time.Millisecond)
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

// ─────────────────────────────────────────────
// TESTS CLIENT
// ─────────────────────────────────────────────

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
	time.Sleep(300 * time.Millisecond)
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
	time.Sleep(300 * time.Millisecond)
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
