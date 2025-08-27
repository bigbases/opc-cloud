package model

type PostgresConfig struct {
	User     string
	Password string
	Host     string
	Port     int64
	DB       string
	SSL      string
}

type RabbitConfig struct {
	User     string
	Password string
	Host     string
	Port     int64
	Vhost    string
	Queue    string
}

type ServerConfig struct {
	SensorPort int64
	Mode       string
	Interval   int64
	ConfigPort int64
}

type CommandConfig struct {
	Host string
	Port int64
}

type ConnectConfig struct {
	Host string
	Port int64
}

type PathConfig struct {
	Schema string
	Grid   string
}

type Config struct {
	RabbitConfig
	PostgresConfig
	ServerConfig
	PathConfig
	ConnectConfig
	CommandConfig
}
