package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func main1() {
	serverAddress := "10.117.232.229:8080"

	conn, err := net.Dial("tcp", serverAddress)
	// conn, err := net.Dial("tcp", "127.0.0.1:8080")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	fmt.Println("servera baglanıldı.")

	go func() {
		reader := bufio.NewScanner(conn)

		for reader.Scan() {
			fmt.Println("\nServer:", reader.Text())
			fmt.Print("Sen: ")
		}

	}()

	keyboard := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("client: ")

		if !keyboard.Scan() {
			return
		}

		message := keyboard.Text()

		_, err := fmt.Fprintln(conn, message)
		if err != nil {
			fmt.Println("mesaj gönderilemedi:", err)
			return
		}
	}
}
