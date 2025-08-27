package kafka

import (
	"context"
	"fmt"
	"github.com/segmentio/kafka-go"
	"log"
	"sync"
	"time"
)

func CreateProducer(hosts []string, topic string) *kafka.Writer {
	w := &kafka.Writer{
		Addr:                   kafka.TCP(hosts...),
		Topic:                  topic,
		RequiredAcks:           1,
		AllowAutoTopicCreation: false,
		BatchSize:              100,
		BatchBytes:             10485760,
		BatchTimeout:           time.Millisecond,
	}

	return w
}

func ProduceMesssage(w *kafka.Writer, msgCh chan []byte, wg *sync.WaitGroup) {
	log.Println("Start Producing")
	defer wg.Done()
	for {
		rawMsg := <-msgCh
		msg := kafka.Message{
			Key:   []byte(fmt.Sprintf("%v", time.Now().Unix())),
			Value: rawMsg,
		}
		ctx := context.Background()
		err := w.WriteMessages(ctx, msg)
		if err != nil {
			log.Printf("Unexpected Error %v\n", err)
		}
		rawMsg = nil
	}
}
