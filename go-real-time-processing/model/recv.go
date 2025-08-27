package model

type Recv struct {
	Header Header      `json:"header"`
	Fields []RecvField `json:"FieldDeviceLayer"`
}

type RecvField struct {
	Name     string        `json:"name"`
	Services []RecvService `json:"field"`
}

type RecvService struct {
	ServiceId int                `json:"service_id"`
	Service   map[string]float64 `json:"service"`
}

type Header struct {
	SiteId    int64 `json:"site_id"`
	Timestamp int64 `json:"timestamp"`
}
