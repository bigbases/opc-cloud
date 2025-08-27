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
