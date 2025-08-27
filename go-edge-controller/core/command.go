package core

import (
	"encoding/json"
	"fmt"
	"github.com/11im/go-preprocess-amqp/util"
	"log"
	"net"
	"time"

	"github.com/11im/go-preprocess-amqp/model"
)

func genConfig(internal model.ConfigSchema) model.Command {
	var res model.Command

	res.Header.SiteId = internal.Header.SiteId
	res.Header.Timestamp = time.Now().Unix()
	res.Header.Host = util.GetIP()
	res.Fields = internal.Fields

	return res
}

func newClient(addr string) net.Conn {
	client, err := net.Dial("tcp", addr)
	if err != nil {
		log.Fatalf("cannot connect to the server : %v", err)
		return nil
	}
	return client
}

func SendConfigToCommand(config model.CommandConfig, internal model.ConfigSchema) {
	commandData := genConfig(internal)
	data, err := json.Marshal(commandData)
	if err != nil {
		log.Println("Error on Marshaling Command Data")
	}

	addr := fmt.Sprintf("%v:%v", config.Host, config.Port)
	conn := newClient(addr)

	for i := 0; i < 10; i += 1 {
		_, err = conn.Write(data)
		if err != nil {
			log.Printf("cannot send data to server %v\n", err)
		} else {
			break
		}
	}
	defer conn.Close()
}
