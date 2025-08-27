package util

import (
	"github.com/11im/go-preprocess-amqp/model"
	"github.com/bigkevmcd/go-configparser"
	"log"
)

func ParseConfig(path string) model.Config {
	res := model.Config{}
	p, err := configparser.NewConfigParserFromFile(path)
	if err != nil {
		log.Fatalf("cannot find server.config from the path %v", err)
	}

	res.RabbitConfig.Host, _ = p.Get("RABBITMQ", "host")
	res.RabbitConfig.Port, _ = p.GetInt64("RABBITMQ", "port")
	res.RabbitConfig.Password, _ = p.Get("RABBITMQ", "password")
	res.RabbitConfig.Vhost, _ = p.Get("RABBITMQ", "vhost")
	res.RabbitConfig.User, _ = p.Get("RABBITMQ", "user")
	res.RabbitConfig.Queue, _ = p.Get("RABBITMQ", "queue")

	res.PostgresConfig.Host, _ = p.Get("POSTGRES", "host")
	res.PostgresConfig.Port, _ = p.GetInt64("POSTGRES", "port")
	res.PostgresConfig.User, _ = p.Get("POSTGRES", "user")
	res.PostgresConfig.Password, _ = p.Get("POSTGRES", "password")
	res.PostgresConfig.DB, _ = p.Get("POSTGRES", "db")
	res.PostgresConfig.SSL, _ = p.Get("POSTGRES", "ssl")

	res.ServerConfig.SensorPort, _ = p.GetInt64("SERVER", "sensor_port")
	res.ServerConfig.Mode, _ = p.Get("SERVER", "mode")
	res.ServerConfig.Interval, _ = p.GetInt64("SERVER", "interval")
	res.ServerConfig.ConfigPort, _ = p.GetInt64("SERVER", "config_port")

	res.PathConfig.Schema, _ = p.Get("PATH", "schema")
	res.PathConfig.Grid, _ = p.Get("PATH", "gridinfo")

	res.ConnectConfig.Host, _ = p.Get("CONNECT", "host")
	res.ConnectConfig.Port, _ = p.GetInt64("CONNECT", "port")

	res.CommandConfig.Host, _ = p.Get("COMMAND", "host")
	res.CommandConfig.Port, _ = p.GetInt64("COMMAND", "port")

	return res
}
