package util

import (
	"github.com/11im/go-rand-gen/model"
	"github.com/bigkevmcd/go-configparser"
	"log"
)

func ParseConfig(path string) model.Config {
	res := model.Config{}
	p, err := configparser.NewConfigParserFromFile(path)
	if err != nil {
		log.Fatalf("cannot find server.config from the path %v", err)
	}

	res.PathConfig.SchemaPath, _ = p.Get("RANDGEN", "schema")
	res.RandConfig.Mode, _ = p.Get("RANDGEN", "mode")
	res.RandConfig.Interval, _ = p.GetFloat64("RANDGEN", "interval")
	res.RandConfig.Ratio, _ = p.GetFloat64("RANDGEN", "ratio")
	res.RandConfig.UpdateInterval, _ = p.GetInt64("RANDGEN", "updateInterval")

	res.ServerConfig.Host, _ = p.Get("RANDGEN.REMOTE", "host")
	res.ServerConfig.Port, _ = p.GetInt64("RANDGEN.REMOTE", "port")

	res.RandConfig.Count, _ = p.GetInt64("RANDGEN.LOCAL", "count")
	res.PathConfig.StorePath, _ = p.Get("RANDGEN.LOCAL", "path")

	return res
}
