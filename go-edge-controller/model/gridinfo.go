package model

type GridHeader struct {
	SiteId            int64 `json:"site_id"`
	EnergyPlatformNum int64 `json:"PlatformLayerNum"`
	FieldDeviceNum    int64 `json:"FieldLayerNum"`
}

type Platform struct {
	Name       string `json:"Name"`
	Broker     string `json:"Broker_IP"`
	Protocol   string `json:"Protocol"`
	Security   string `json:"Security"`
	Cipher     string `json:"Cipher Algorithm"`
	RoutingKey string `json:"Routing Key"`
}

type FieldInfo struct {
	FieldId    string      `json:"fieldId"`
	Name       string      `json:"Name"`
	Components []Component `json:"components"`
	Roles      []Role      `json:"roles"`
}

type Component struct {
	Device string `json:"Device"`
}

type Role struct {
	Role string `json:"role"`
}

type GridInfo struct {
	GridInfo     GridHeader  `json:"header"`
	PlatformInfo Platform    `json:"PlatformLayer"`
	FieldInfo    []FieldInfo `json:"FieldDeviceLayer"`
}
