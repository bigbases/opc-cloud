package model

type InternalConfSchema struct {
	Header Header              `json:"header"`
	Fields []InternalConfField `json:"fielddevicelayer"`
}

type Header struct {
	SiteId    int64  `json:"site_id"`
	Timestamp int64  `json:"timestamp"`
	Host      string `json:"host,omitempty"`
}

type InternalConfField struct {
	Name     string                `json:"name"`
	Services []InternalConfService `json:"field"`
}

type InternalConfService struct {
	Id      string               `json:"service_id"`
	Sensors []InternalConfSensor `json:"service"`
}

type InternalConfSensor struct {
	Name      string  `json:"name"`
	Threshold float64 `json:"threshold"`
	Timestep  int     `json:"timestep"`
}
