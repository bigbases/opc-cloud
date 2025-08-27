package util

import (
	"encoding/json"
	"github.com/11im/go-central-processing/model"
	"log"
	"os"
)

func LoadInternalConf(path []string) map[int64]*model.InternalConfSchema {
	res := map[int64]*model.InternalConfSchema{}

	for idx, _ := range path {
		singleInternalConf := loadSingleInternalConf(path[idx])
		id := singleInternalConf.Header.SiteId
		res[id] = &singleInternalConf
	}

	return res
}

func loadSingleInternalConf(path string) model.InternalConfSchema {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("cannot open InternalConf file : %v", path)
	}
	var j model.InternalConfSchema

	if err = json.Unmarshal(data, &j); err != nil {
		log.Fatalf("cannot parse InternalConf file, %v", err)
	}

	initInternalConf(&j)
	return j
}

func initInternalConf(schema *model.InternalConfSchema) {
	for fIdx, _ := range schema.Fields {
		for servIdx, _ := range schema.Fields[fIdx].Services {
			for sensorIdx, _ := range schema.Fields[fIdx].Services[servIdx].Sensors {
				var LastVal float64 = 0
				Remain := float64(schema.Fields[fIdx].Services[servIdx].Sensors[sensorIdx].Timestep) * schema.Fields[fIdx].Services[servIdx].Sensors[sensorIdx].Interval
				schema.Fields[fIdx].Services[servIdx].Sensors[sensorIdx].LastValue = &LastVal
				schema.Fields[fIdx].Services[servIdx].Sensors[sensorIdx].RemainTime = &Remain
			}
		}
	}
}
