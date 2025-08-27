package util

import (
	"encoding/json"
	"github.com/11im/go-rand-gen/model"
	"log"
	"os"
)

func LoadSchema(path string) model.Schema {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("cannot open config file, no such file : %v", path)
	}
	var j model.Schema
	if err = json.Unmarshal([]byte(data), &j); err != nil {
		log.Fatalf("cannot parse config file, %v", err)
	}
	return j
}
