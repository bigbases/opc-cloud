package model

type Config struct {
	Server
}

type Server struct {
	ServerPort int64
	ClientPort int64
	SchemaPath string
	GridPath   string
}
