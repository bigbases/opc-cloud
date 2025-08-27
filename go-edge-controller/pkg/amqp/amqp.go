package amqp

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"

	"github.com/11im/go-preprocess-amqp/model"
	amqp "github.com/rabbitmq/amqp091-go"
)

func newConn(user, password, host string, port int, vhost string) *amqp.Connection {
	conn, err := amqp.Dial(fmt.Sprintf("amqp://%v:%v@%v:%v/%v", user, password, host, port, vhost))
	if err != nil {
		log.Fatalf("Cannot Connect to RabbitMQ : %v", err)
	}
	return conn
}

func createQueue(name string, conn *amqp.Connection) {
	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Connection Error : %v", err)
	}
	defer ch.Close()

	_, err = ch.QueueDeclare(name, true, false, false, false, nil)
	if err != nil {
		log.Fatalf("Cannot Create Queue : %v", err)
	}
}

func PubMsg(create bool, cfg model.RabbitConfig, msgCh chan model.ResSchema, ctx context.Context, wg *sync.WaitGroup) {
	conn := newConn(cfg.User, cfg.Password, cfg.Host, int(cfg.Port), cfg.Vhost)
	if create {
		createQueue(cfg.Queue, conn)
	}

	ch, err := conn.Channel()
	ch.QueueBind("test.queue", "test.route", "amq.direct", false, nil)
	if err != nil {
		log.Fatalf("Connection Error : %v", err)
	}

	defer wg.Done()
	defer conn.Close()
	defer ch.QueueUnbind("test.queue", "test.route", "amq.direct", nil)

	rabbitCtx := context.Background()

	for {
		select {
		case <-ctx.Done():
			return
		default:
			m := <-msgCh
			jsonbyte, _ := json.Marshal(m)
			msg := amqp.Publishing{
				Body:         jsonbyte,
				ContentType:  "text/plain",
				DeliveryMode: amqp.Persistent,
			}
			err = ch.PublishWithContext(rabbitCtx, "amq.direct", "test.route", false, false, msg)
			if err != nil {
				log.Fatalf("Cannot Publish Message to Queue : %v", err)
			}
		}
	}
}
