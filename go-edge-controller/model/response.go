package model

type ResSchema struct {
	Header Header     `json:"header"`
	Fields []ResField `json:"fielddevicelayer"`
}

type ResField struct {
	Name     string       `json:"name"`
	Services []ResService `json:"field"`
}

type ResService struct {
	Id      string             `json:"service_id"`
	Sensors map[string]float64 `json:"service"`
}
