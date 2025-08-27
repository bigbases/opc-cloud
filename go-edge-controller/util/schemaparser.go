package util

import (
	"encoding/json"
	"github.com/11im/go-preprocess-amqp/model"
	"log"
	"os"
)

func LoadConfig(path string) model.ConfigSchema {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("cannot open config file : %v", path)
	}
	var j model.ConfigSchema

	if err = json.Unmarshal(data, &j); err != nil {
		log.Fatalf("cannot parse config file, %v", err)
	}

	initConfig(&j)
	return j
}

func initConfig(schema *model.ConfigSchema) {
	for fIdx, _ := range schema.Fields {
		for servIdx, _ := range schema.Fields[fIdx].Services {
			for sensorIdx, _ := range schema.Fields[fIdx].Services[servIdx].Sensors {
				var LastVal float64 = 0
				if schema.Fields[fIdx].Services[servIdx].Sensors[sensorIdx].Interval == 0 {
					schema.Fields[fIdx].Services[servIdx].Sensors[sensorIdx].Interval = 1
				}
				Remain := float64(schema.Fields[fIdx].Services[servIdx].Sensors[sensorIdx].Timestep) * schema.Fields[fIdx].Services[servIdx].Sensors[sensorIdx].Interval
				schema.Fields[fIdx].Services[servIdx].Sensors[sensorIdx].LastValue = &LastVal
				schema.Fields[fIdx].Services[servIdx].Sensors[sensorIdx].RemainTime = &Remain
			}
		}
	}
}
