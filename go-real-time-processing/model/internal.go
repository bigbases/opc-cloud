package model

type InternalSchema struct {
	Header Header          `json:"header"`
	Fields []InternalField `json:"fielddevicelayer"`
}

type InternalField struct {
	Name     string            `json:"name"`
	Services []InternalService `json:"field"`
}

type InternalService struct {
	Id      int                `json:"service_id"`
	Sensors map[string]float64 `json:"service"`
}
