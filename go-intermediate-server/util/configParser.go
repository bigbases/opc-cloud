package util

import (
	"github.com/11im/go-command/model"
	"github.com/bigkevmcd/go-configparser"
	"log"
)

func ParseConfig(path string) model.Config {
	res := model.Config{}
	p, err := configparser.NewConfigParserFromFile(path)

	if err != nil {
		log.Fatalf("cannot find server.config from the path %v", err)
	}

	res.Server.ServerPort, _ = p.GetInt64("SERVER", "serverPort")
	res.Server.ClientPort, _ = p.GetInt64("SERVER", "clientPort")
	res.Server.SchemaPath, _ = p.Get("SERVER", "schemaPath")
	res.Server.GridPath, _ = p.Get("SERVER", "gridConfigPath")
	return res
}
