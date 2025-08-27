package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"sync"

	"github.com/11im/go-command/constants"
	"github.com/11im/go-command/core"
	"github.com/11im/go-command/model"
	"github.com/11im/go-command/util"
)

func main() {
	configPath := flag.String("config", "../config/server.config", "Configuration File Path")
	flag.Parse()
	cfg := util.ParseConfig(*configPath)

	var wg sync.WaitGroup
	var gridMap model.GridInfoMap
	recvCh := make(chan model.InternalConfSchema, constants.MaxBytes)

	wg.Add(1)
	go core.NewServer(&gridMap, recvCh, &cfg, &wg)

	wg.Add(1)
	go func() {
		for {
			select {
			case unMarshaledMsg := <-recvCh:
				_, err := gridMap.Map[unMarshaledMsg.Header.SiteId]
				if err != true {
					log.Println("No Such Site :", unMarshaledMsg.Header.SiteId)
					continue
				}

				addr := fmt.Sprintf("%v:%v", gridMap.Map[unMarshaledMsg.Header.SiteId].Host, cfg.ClientPort)
				client := core.NewClient(addr)

				marshaledMsg, marshalErr := json.Marshal(unMarshaledMsg)
				if marshalErr != nil {
					log.Println("Cannot Marshal Received Json :", marshalErr)
					continue
				}
				client.Write(marshaledMsg)
				client.Close()
			}
		}
	}()
	wg.Wait()
}
