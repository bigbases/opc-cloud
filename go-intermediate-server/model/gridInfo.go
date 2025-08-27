package model

type GridInfoMap struct {
	Map map[int64]GridIp
}

type GridIp struct {
	SiteId int64
	Host   string
}
