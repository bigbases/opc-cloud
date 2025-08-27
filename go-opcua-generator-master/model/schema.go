package model

type Schema struct {
	Header Header  `json:"header"`
	Fields []Field `json:"fielddevicelayer"`
}
type Header struct {
	SiteId    int   `json:"site_id"`
	Timestamp int64 `json:"timestamp"`
}

type Sensor struct {
	Name    string  `json:"name"`
	Mean    float64 `json:"mean"`
	Std     float64 `json:"std"`
	Anomaly float64 `json:"anomaly"`
}

type DefaultSensor struct {
	Sensor
}

type CumulateSensor struct {
	Sensor
	LastVal *float64 `json:"lastval"`
}

type StairSensor struct {
	Sensor
	RemainStep      *int     `json:"remainstep"`
	LastVal         *float64 `json:"lastval"`
	StepRatio       float64  `json:"stepratio"`
	OnStairRatio    float64  `json:"onstair"`
	MaxStepDuration int      `json:"maxduration"`
}
type DiscreteSensor struct {
	Sensor
	ValueSlice []float64 `json:"values"`
}

type Service struct {
	ServiceId string           `json:"service_id"`
	Stair     []StairSensor    `json:"stair"`
	Discrete  []DiscreteSensor `json:"discrete"`
	Default   []DefaultSensor  `json:"default"`
	Cumulate  []CumulateSensor `json:"cumulate"`
}

type Field struct {
	Name     string    `json:"name"`
	Services []Service `json:"services"`
}
