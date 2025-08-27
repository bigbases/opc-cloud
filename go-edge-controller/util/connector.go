package util

import (
	"bytes"
	"fmt"
	"github.com/11im/go-preprocess-amqp/model"
	"log"
	"net/http"
)

func GenConnectorInfo(rabbit model.RabbitConfig, siteId int) string {
	var host string
	if rabbit.Host == "localhost" {
		host = GetIP()
	} else {
		host = rabbit.Host
	}

	res := fmt.Sprintf(`{
       "name": "rabbitmq%v",
       "config": {
           "connector.class": "com.ibm.eventstreams.connect.rabbitmqsource.RabbitMQSourceConnector",
           "rabbitmq.username": "%v",
           "rabbitmq.password": "%v",
           "acks": "1",
           "task.max": "3",
           "rabbitmq.queue": "%v",
           "bootstrap.servers": "kafka1:9092,kafka2:9092,kafka3:9092",
           "rabbitmq.virtual.host": "%v",
           "rabbitmq.port": "%v",
           "rabbitmq.host": "%v",
           "kafka.topic": "test.raw",
           "value.converter": "org.apache.kafka.connect.storage.StringConverter",
           "key.converter": "org.apache.kafka.connect.storage.StringConverter"
       }
   }`,
		siteId, rabbit.User, rabbit.Password, rabbit.Queue, rabbit.Vhost, rabbit.Port, host,
	)
	return res
}

func SendConnectConfig(connectConfig string, config model.ConnectConfig) {
	url := fmt.Sprintf("http://%v:%v/connectors/", config.Host, config.Port)
	data := []byte(connectConfig)

	response, err := http.Post(url, "application/json", bytes.NewBuffer(data))
	if err != nil {
		fmt.Println("Failed to Post Connect Config:", err)
		return
	}
	defer response.Body.Close()
}

func SendDelete(config model.ConnectConfig, siteId int) {
	url := fmt.Sprintf("http://%v:%v/connectors/rabbitmq%v", config.Host, config.Port, siteId)
	response, err := http.NewRequest("Delete", url, nil)
	if err != nil {
		log.Println("Failed to delete Connector :", err)
	}
	defer response.Body.Close()
}
