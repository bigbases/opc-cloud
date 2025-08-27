package main

import (
	"flag"
	"fmt"
	"github.com/11im/go-central-processing/constants"
	"github.com/11im/go-central-processing/core"
	"github.com/11im/go-central-processing/model"
	ka "github.com/11im/go-central-processing/pkg/kafka"
	"github.com/11im/go-central-processing/util"
	"github.com/segmentio/kafka-go"
	"log"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
)

func main() {
	configPath := flag.String("config", "../config/server.config", "Configuration File Path")
	flag.Parse()

	cfg := util.ParseConfig(*configPath)

	prodHosts := strings.Split(cfg.Producer.Host, ",")
	conHosts := strings.Split(cfg.Consumer.Host, ",")
	paths := strings.Split(cfg.Server.Schema, ",")

	// Load Configs
	internalConfigs := util.LoadInternalConf(paths)
	var consumers = []*kafka.Reader{}
	var producers = []*kafka.Writer{}

	wg := sync.WaitGroup{}

	// Create Channel
	recvCh := make(chan []byte, constants.MaxBytes*100)
	internalCh := make(chan model.InternalSchema, constants.MaxBytes*100)
	resCh := make(chan []byte, constants.MaxBytes*100)
	end := make(chan os.Signal, 1)

	// create Consumer Group
	for i := int64(0); i < cfg.Consumer.Num; i++ {
		consumers = append(consumers, ka.CreateConsumerGroup(conHosts, cfg.Consumer.Topic, cfg.Consumer.Group))
	}

	// create Writers
	for i := int64(0); i < cfg.Producer.Num; i++ {
		producers = append(producers, ka.CreateProducer(prodHosts, cfg.Producer.Topic))
	}

	// start Consuming
	for _, consumer := range consumers {
		wg.Add(1)
		log.Println("Start Consuming")
		go ka.ConsumeGroup(consumer, recvCh, &wg)
	}

	wg.Add(10)
	go core.CheckMsg(internalConfigs, recvCh, internalCh, cfg.Mode, &wg)
	go core.CheckMsg(internalConfigs, recvCh, internalCh, cfg.Mode, &wg)
	go core.CheckMsg(internalConfigs, recvCh, internalCh, cfg.Mode, &wg)
	go core.CheckMsg(internalConfigs, recvCh, internalCh, cfg.Mode, &wg)
	go core.CheckMsg(internalConfigs, recvCh, internalCh, cfg.Mode, &wg)
	go core.CheckMsg(internalConfigs, recvCh, internalCh, cfg.Mode, &wg)
	go core.CheckMsg(internalConfigs, recvCh, internalCh, cfg.Mode, &wg)
	go core.CheckMsg(internalConfigs, recvCh, internalCh, cfg.Mode, &wg)
	go core.CheckMsg(internalConfigs, recvCh, internalCh, cfg.Mode, &wg)
	go core.CheckMsg(internalConfigs, recvCh, internalCh, cfg.Mode, &wg)

	wg.Add(10)
	go core.ParseJson(internalCh, resCh, &wg)
	go core.ParseJson(internalCh, resCh, &wg)
	go core.ParseJson(internalCh, resCh, &wg)
	go core.ParseJson(internalCh, resCh, &wg)
	go core.ParseJson(internalCh, resCh, &wg)
	go core.ParseJson(internalCh, resCh, &wg)
	go core.ParseJson(internalCh, resCh, &wg)
	go core.ParseJson(internalCh, resCh, &wg)
	go core.ParseJson(internalCh, resCh, &wg)
	go core.ParseJson(internalCh, resCh, &wg)
	go core.ParseJson(internalCh, resCh, &wg)

	// Start Producing
	for _, producer := range producers {
		wg.Add(1)
		log.Println("Start Producing")
		go ka.ProduceMesssage(producer, resCh, &wg)
	}

	// Start Parsing

	wg.Wait()

	// Capture Ctrl C
	signal.Notify(end, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-end
		for _, consumer := range consumers {
			consumer.Close()
		}
		for _, producer := range producers {
			producer.Close()
		}
	}()
	defer fmt.Println("Terminated")
}
