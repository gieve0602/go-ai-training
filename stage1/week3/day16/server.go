package main

import (
	"errors"
	"io"
	"log"
	"net"
)

func handleConnection(conn net.Conn) error {
	defer conn.Close()
	for {
		result, err := ReadMessage(conn)
		if errors.Is(err, io.EOF) {
			log.Println("conn closed by client")
			return nil
		}
		if err != nil {
			log.Printf("connection read data error: %v\n", err)
			return err
		}
		if err := WriteMessage(conn, result); err != nil {
			log.Printf("connection write data error: %v\n", err)
			return err
		}
	}
}
