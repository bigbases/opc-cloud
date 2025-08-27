package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/go-co-op/gocron"

	"github.com/11im/go-rand-gen/core"
	"github.com/11im/go-rand-gen/model"
	"github.com/11im/go-rand-gen/util"
)

func main() {
	wg := sync.WaitGroup{}

	path := flag.String("path", "../config/rand.config", "Path of Config File")
	flag.Parse()
	cfg := util.ParseConfig(*path)
	schema := util.LoadSchema(cfg.SchemaPath)
	wg.Add(1)
	go func() {
		if cfg.Mode == "REMOTE" || cfg.Mode == "remote" {
			scheduler(&schema, cfg)
		} else if cfg.Mode == "LOCAL" || cfg.Mode == "local" {
			genStaticDta(&schema, cfg, time.Now().Unix())
		}
	}()
	wg.Add(1)
	go func() {
		time.Sleep(time.Second * time.Duration(cfg.UpdateInterval))
		updateStd(&schema, cfg)
	}()
	wg.Wait()
}

func genRealtimeData(schema *model.Schema) []byte {
	res := model.Response{}
	res.Header = model.Header{
		SiteId:    schema.Header.SiteId,
		Timestamp: time.Now().UnixNano(),
	}
	for i, _ := range schema.Fields {
		field := schema.Fields[i] // 필드 값을 복사해서 새 변수에 저장
		fieldData := core.GenField(&field)
		res.Fields = append(res.Fields, *fieldData)
	}
	jsonbyte, _ := json.Marshal(res)
	return jsonbyte
}

func scheduler(schema *model.Schema, config model.Config) error {
	addr := fmt.Sprintf("%v:%v", config.Host, config.Port)
	net := core.NewClient(addr)
	duration := int(1000 * config.RandConfig.Interval)
	s := gocron.NewScheduler(time.UTC)
	_, err := s.Every(duration).Milliseconds().Do(func() {
		core.SendData(net, genRealtimeData(schema))
	})
	if err != nil {
		log.Println(err)
	}
	s.StartBlocking()
	defer net.Close()
	return nil
}

func genStaticDta(schema *model.Schema, config model.Config, timestamp int64) {
	res := model.Response{}

	name := config.StorePath + "data"
	for i := int64(0); i < config.Count; i++ {
		res.Header = model.Header{
			SiteId:    schema.Header.SiteId,
			Timestamp: timestamp + int64(time.Second.Seconds())*i,
		}

		for j, _ := range schema.Fields {
			field := &model.ResField{}
			field = core.GenField(&schema.Fields[j])
			res.Fields = append(res.Fields, *field)
		}
		jsonbyte, _ := json.Marshal(res)
		os.WriteFile(fmt.Sprintf("%v%v.json", name, i), jsonbyte, 0644)
	}
}

func updateStd(schema *model.Schema, config model.Config) {
	duration := int(config.UpdateInterval)
	s := gocron.NewScheduler(time.UTC)
	_, err := s.Every(duration).Seconds().Do(func() {
		core.UpdateStd(schema, config.Ratio)
	})
	if err != nil {
		log.Println(err)
	}
	s.StartBlocking()
}
