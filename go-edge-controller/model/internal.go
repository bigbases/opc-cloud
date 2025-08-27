package model

type ConfigSchema struct {
	Header Header
	Fields []ConfigField `json:"fielddevicelayer"`
}

type ConfigField struct {
	Name     string          `json:"name"`
	Services []ConfigService `json:"field"`
}

type ConfigService struct {
	Id      string         `json:"service_id"`
	Sensors []ConfigSensor `json:"service"`
}

type ConfigSensor struct {
	Name       string   `json:"name"`
	Threshold  float64  `json:"threshold"`
	Timestep   int      `json:"timestep"`
	Interval   float64  `json:"interval"`
	LastValue  *float64 `json:"-"`
	RemainTime *float64 `json:"-"`
}
