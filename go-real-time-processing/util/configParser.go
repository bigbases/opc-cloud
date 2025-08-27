package util

import (
	"github.com/11im/go-central-processing/model"
	"github.com/bigkevmcd/go-configparser"
	"log"
)

func ParseConfig(path string) model.Config {
	res := model.Config{}
	p, err := configparser.NewConfigParserFromFile(path)

	if err != nil {
		log.Fatalf("cannot find server.config from the path %v", err)
	}

	res.Producer.Num, _ = p.GetInt64("PRODUCER", "number")
	res.Producer.Host, _ = p.Get("PRODUCER", "hosts")
	res.Producer.Topic, _ = p.Get("PRODUCER", "topic")

	res.Consumer.Num, _ = p.GetInt64("CONSUMER", "number")
	res.Consumer.Host, _ = p.Get("CONSUMER", "hosts")
	res.Consumer.Topic, _ = p.Get("CONSUMER", "topic")
	res.Consumer.Group, _ = p.Get("CONSUMER", "group")

	res.Server.Mode, _ = p.Get("SERVER", "mode")
	res.Server.Schema, _ = p.Get("SERVER", "schema")
	return res
}
