package model

type Config struct {
	Producer
	Consumer
	Server
}

type Producer struct {
	Num   int64
	Host  string
	Topic string
}

type Consumer struct {
	Num   int64
	Group string
	Host  string
	Topic string
}
type Server struct {
	Mode   string
	Schema string
}
