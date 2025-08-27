package core

import (
	"log"
	"net"
)

func NewClient(addr string) net.Conn {
	client, err := net.Dial("tcp", addr)
	if err != nil {
		log.Fatalf("cannot connect to the server : %v", err)
		return nil
	}
	return client
}

func SendData(conn net.Conn, msg []byte) {
	_, err := conn.Write(msg)
	if err != nil {
		log.Fatalf("cannot send data to server %v", err)
	}
}
