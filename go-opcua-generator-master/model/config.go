package model

type Config struct {
	RandConfig
	ServerConfig
	PathConfig
}

type RandConfig struct {
	Mode           string
	Count          int64
	Interval       float64
	Ratio          float64
	UpdateInterval int64
}

type ServerConfig struct {
	Host string
	Port int64
}

type PathConfig struct {
	StorePath  string
	SchemaPath string
}
