package model

type InternalConfSchema struct {
	Header Header
	Fields []InternalConfField `json:"fielddevicelayer"`
}

type InternalConfField struct {
	Name     string                `json:"name"`
	Services []InternalConfService `json:"field"`
}

type InternalConfService struct {
	Id      int                  `json:"service_id"`
	Sensors []InternalConfSensor `json:"service"`
}

type InternalConfSensor struct {
	Name       string  `json:"name"`
	Threshold  float64 `json:"threshold"`
	Timestep   int     `json:"timestep"`
	Interval   float64 `json:"interval"`
	LastValue  *float64
	RemainTime *float64
}
