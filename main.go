package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"strconv"
	"strings"
)

func main() {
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

		go handleConnection(conn)

	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)

	args, err := readCommand(reader)
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(args)

	if _, err := conn.Write([]byte("+PONG\r\n")); err != nil {
		log.Println("error")
	}
}

func readCommand(r *bufio.Reader) ([]string, error) {
	var num int

	message, err := r.ReadString('\n')
	if err != nil {
		fmt.Println("EOF")
		return nil, err
	}

	message = strings.TrimSuffix(message, "\r\n")
	if message[0] == '*' {

		num, err = strconv.Atoi(message[1:])
		if err != nil {
			return nil, err
		}
	}

	args := make([]string, 0, num)

	for range num {
		line, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}

		line = strings.TrimSuffix(line, "\r\n")
		length, err := strconv.Atoi(line[1:])
		if err != nil {
			return nil, err
		}

		buff := make([]byte, length+2)
		if _, err := io.ReadFull(r, buff); err != nil {
			return nil, err
		}

		args = append(args, string(buff[:length]))
	}

	return args, nil
}
