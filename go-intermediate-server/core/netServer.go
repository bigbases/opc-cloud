package core

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/11im/go-command/constants"
	"github.com/11im/go-command/model"
	"io"
	"log"
	"net"
	"os"
	"sync"
)

func NewServer(gridMap *model.GridInfoMap, recv chan model.InternalConfSchema, config *model.Config, wg *sync.WaitGroup) {
	gridMap.Map = map[int64]model.GridIp{}

	l, err := net.Listen("tcp", fmt.Sprintf(":%v", config.ServerPort))

	if err != nil {
		log.Fatalf("error in tcp server %v", err)
	}

	for {
		conn, err := l.Accept()
		if err != nil {
			log.Fatalf("error in tcp server %v", err)
		}
		handler(conn, recv, config, gridMap)
	}

	defer wg.Done()
	defer l.Close()
}

func handler(conn net.Conn, recvCh chan model.InternalConfSchema, config *model.Config, gridMap *model.GridInfoMap) {
	recv := make([]byte, constants.MaxBytes)
	var marshaledMsg model.InternalConfSchema
	var grid model.GridIp

	for {
		n, err := conn.Read(recv)

		if err != nil {
			if err == io.EOF {
				log.Println("Connection Closed by Client : ", conn.RemoteAddr().String())
			}
			return
		}

		if n > 0 {
			rawMsg := bytes.Trim(recv[:n], "\x00")
			err = json.Unmarshal([]byte(rawMsg), &marshaledMsg)
			if err != nil {
				log.Println("Error in Marshaling Received Message :", err)
			}

			// From Command Server
			if len(marshaledMsg.Header.Host) > 0 {
				gridPath := fmt.Sprintf("%v/%v", config.Server.GridPath, marshaledMsg.Header.SiteId)
				err = os.WriteFile(gridPath, rawMsg, os.FileMode(0644))
				if err != nil {
					log.Println("Error in Saving received config from Grid :", err)
				}
				grid.SiteId = marshaledMsg.Header.SiteId
				grid.Host = marshaledMsg.Header.Host
				gridMap.Map[grid.SiteId] = grid
			} else {
				schemaPath := fmt.Sprintf("%v/%v", config.Server.SchemaPath, marshaledMsg.Header.SiteId)
				err = os.WriteFile(schemaPath, rawMsg, os.FileMode(0644))
				if err != nil {
					log.Println("Error in Saving received config from Metric Server :", err)
				}
				recvCh <- marshaledMsg
			}
		}
	}
}
