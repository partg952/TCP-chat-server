package main

import (
	"fmt"
	"net"
)

func handleConnection(client net.Conn) {
	defer client.Close()

	response := make([]byte, 1024)
	n, err := client.Read(response)
	if err != nil {
		fmt.Printf("An error occurred while reading client data: %v\n", err)
		return
	}

	fmt.Println("Response from the client:", string(response[:n]))
}

func main() {
	connec, err := net.Listen("tcp", "localhost:8080")
	if err != nil {
		fmt.Printf("An error occurred while starting server: %v\n", err)
		return
	}
	defer connec.Close()

	fmt.Println("Server listening at 8080")

	for {
		client, err := connec.Accept()
		if err != nil {
			fmt.Printf("An error occurred while accepting a connection: %v\n", err)
			continue
		}

		go handleConnection(client)
	}
}
