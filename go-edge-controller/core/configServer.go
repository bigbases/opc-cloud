package core

import (
	"bytes"
	"context"
	"fmt"
	"github.com/11im/go-preprocess-amqp/config"
	"io"
	"log"
	"net"
	"os"
	"sync"
)

func NewConfigServer(port int64, sigChan chan int, path string, ctx context.Context, wg *sync.WaitGroup) {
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
			configHandler(conn, sigChan, path)
		}
	}
}

func configHandler(conn net.Conn, sigChan chan int, path string) {
	recv := make([]byte, config.MaxBytes)

	for {
		n, err := conn.Read(recv)

		if err != nil {
			if err == io.EOF {
				log.Println("Connection Closed by Client : ", conn.RemoteAddr().String())
			}
			return
		}

		if n > 0 {
			tmp := bytes.Trim(recv[:n], "\x00")
			err = os.WriteFile(path, tmp, os.FileMode(0644))
			if err != nil {
				log.Println("Error in Saving received config :", err)
			}
			sigChan <- 1
		}
	}
}
