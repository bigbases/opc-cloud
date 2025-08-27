package model

type ResSensor struct {
	Name  string  `json:"name"`
	Value float64 `json:"value"`
}

type ResService struct {
	ServiceId string      `json:"service_id"`
	Sensors   []ResSensor `json:"service"`
}

type ResField struct {
	Name     string       `json:"name"`
	Services []ResService `json:"field"`
}

type Response struct {
	Header Header     `json:"header"`
	Fields []ResField `json:"FieldDeviceLayer"`
}
