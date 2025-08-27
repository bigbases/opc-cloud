package core

import (
	"encoding/json"
	"github.com/11im/go-central-processing/constants"
	"github.com/11im/go-central-processing/model"
	"log"
	"sync"
)

func ParseJson(internalCh chan model.InternalSchema, resCh chan []byte, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		internal := <-internalCh

		for fIdx := range internal.Fields {
			for sIdx := range internal.Fields[fIdx].Services {
				res := map[string]interface{}{}
				res[constants.SiteId] = internal.Header.SiteId
				res[constants.Timestamp] = internal.Header.Timestamp
				res[constants.FieldId] = internal.Fields[fIdx].Name
				res[constants.ServiceId] = internal.Fields[fIdx].Services[sIdx].Id
				for key, val := range internal.Fields[fIdx].Services[sIdx].Sensors {
					res[key] = val
				}
				resMsg, err := json.Marshal(res)

				if err != nil {
					log.Fatalf("cannot marshal data to json : %v", err)
				}

				resCh <- resMsg
			}
		}
	}
}
