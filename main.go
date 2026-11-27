package main

import (
	"bufio"
	"fmt"
	"log"
	"net"

	"github.com/sljivkov/godis/store/kv"
)

func main() {
	store := kv.NewStore(10)
	handler := NewHandler(store)

	listener, err := net.Listen("tcp", ":6379")
	if err != nil {
		log.Fatalf("Error listening: %v", err)
	}

	fmt.Println("TCP Serving on :6379")

	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Error accepting conn:", err)
			continue
		}

		go handleConnection(conn, handler)

	}
}

func handleConnection(conn net.Conn, handler Handler) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	for {

		output, err := handler.handle(reader)
		if err != nil {
			return
		}

		if _, err := conn.Write(output); err != nil {
			log.Println("error writing: ", err)
			return
		}
	}
}
