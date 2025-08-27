package model

type Command struct {
	Header CommandHeader
	Fields []ConfigField `json:"fielddevicelayer"`
}

type CommandHeader struct {
	SiteId    int    `json:"site_id"`
	Timestamp int64  `json:"timestamp"`
	Host      string `json:"host"`
}
