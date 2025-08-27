package core

import (
	"context"
	"fmt"
	"github.com/11im/go-preprocess-amqp/config"
	"io"
	"log"
	"net"
	"sync"
)

func NewSensorServer(port int64, ch chan []byte, ctx context.Context, wg *sync.WaitGroup) {
	l, err := net.Listen("tcp", fmt.Sprintf(":%v", port))
	if err != nil {
		log.Fatalf("error in tcp server %v", err)
	}

	defer wg.Done()
	defer l.Close()

	for {
		select {
		case <-ctx.Done():
			return
		default:
			conn, err := l.Accept()
			if err != nil {
				log.Fatalf("error in tcp server %v", err)
			}
			sensorHandler(conn, ch)
		}
	}

}

func sensorHandler(conn net.Conn, ch chan []byte) error {
	recv := make([]byte, config.MaxBytes)

	for {
		n, err := conn.Read(recv)
		if err != nil {
			if err == io.EOF {
				log.Println("Connection Closed by Client : ", conn.RemoteAddr().String())
			}
			return err
		}
		if n > 0 {
			ch <- recv[:n]
		}
	}
}
