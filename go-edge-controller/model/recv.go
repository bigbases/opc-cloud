package model

type RecvSchema struct {
	Header Header      `json:"header"`
	Fields []RecvField `json:"fielddevicelayer"`
}
type Header struct {
	SiteId    int   `json:"site_id"`
	Timestamp int64 `json:"timestamp"`
}

type RecvSensor struct {
	Name  string  `json:"name"`
	Value float64 `json:"value"`
}

type RecvService struct {
	ServiceId string       `json:"service_id"`
	Sensors   []RecvSensor `json:"service"`
}

type RecvField struct {
	Name     string        `json:"name"`
	Services []RecvService `json:"field"`
}
