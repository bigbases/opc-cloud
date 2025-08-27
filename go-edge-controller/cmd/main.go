package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"github.com/11im/go-preprocess-amqp/config"
	"github.com/11im/go-preprocess-amqp/core"
	"github.com/11im/go-preprocess-amqp/model"
	"github.com/11im/go-preprocess-amqp/pkg/amqp"
	"github.com/11im/go-preprocess-amqp/util"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
)

func main() {
	path := flag.String("path", "../config/server.config", "Path of Config File")
	rabbit := flag.Bool("create", true, "create queue or not")

	flag.Parse()
	cfg := util.ParseConfig(*path)

	wg := sync.WaitGroup{}

	sigChan := make(chan int, 1)

	recvMsg := make(chan []byte, config.MaxBytes)
	internalMsg := make(chan model.RecvSchema, config.MaxBytes)
	resMsg := make(chan model.ResSchema, config.MaxBytes)

	end := make(chan os.Signal, 1)
	signal.Notify(end, os.Interrupt, syscall.SIGTERM)

	ctx, cancel := context.WithCancel(context.Background())

	wg.Add(1)
	go core.NewSensorServer(cfg.ServerConfig.SensorPort, recvMsg, ctx, &wg)

	wg.Add(1)
	go core.NewConfigServer(cfg.ServerConfig.ConfigPort, sigChan, cfg.PathConfig.Schema, ctx, &wg)

	wg.Add(1)
	go parsingSensorData(recvMsg, internalMsg, ctx, &wg)

	wg.Add(1)
	go checkSensorData(internalMsg, resMsg, cfg, cfg.PathConfig.Schema, sigChan, ctx, &wg)

	wg.Add(1)
	go amqp.PubMsg(*rabbit, cfg.RabbitConfig, resMsg, ctx, &wg)

	//// postgresql.UploadMetadata(cfg)
	go func() {
		<-end
		cancel()
	}()

	wg.Wait()

}

func parsingSensorData(recvMsg chan []byte, internalMsg chan model.RecvSchema, ctx context.Context, wg *sync.WaitGroup) {
	internal := model.RecvSchema{}
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		default:
			msg := <-recvMsg
			bytes.Trim(msg, "\x00")
			if err := json.Unmarshal(msg, &internal); err != nil {
				log.Printf("Error in Parsing Received MSG %v", err)
				continue
			}
			internalMsg <- internal
		}
	}
}

func checkSensorData(internalMsg chan model.RecvSchema, resMsg chan model.ResSchema, cfg model.Config, path string, sigChan <-chan int, ctx context.Context, wg *sync.WaitGroup) {
	schema := util.LoadConfig(path)
	core.SendConfigToCommand(cfg.CommandConfig, schema)
	mode := &mode{Mode: "default"}

	siteId := schema.Header.SiteId
	connectConfig := util.GenConnectorInfo(cfg.RabbitConfig, siteId)
	util.SendConnectConfig(connectConfig, cfg.ConnectConfig)

	defer wg.Done()
	defer util.SendDelete(cfg.ConnectConfig, siteId)

	for {
		select {
		case <-ctx.Done():
			return
		case <-sigChan:
			schema = util.LoadConfig(path)
			core.SendConfigToCommand(cfg.CommandConfig, schema)
			mode.SetMode(cfg.Mode)
		default:
			internal := <-internalMsg
			res := core.CheckMsg(&schema, internal, mode.Mode)
			resMsg <- res
		}
	}
}

type mode struct {
	mu   sync.Mutex
	Mode string
}

func (m *mode) SetMode(newMode string) {
	m.mu.Lock()
	m.Mode = newMode
	m.mu.Unlock()
}
