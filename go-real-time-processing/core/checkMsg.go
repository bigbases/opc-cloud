package core

import (
	"encoding/json"
	"github.com/11im/go-central-processing/model"
	"log"
	"math"
	"sync"
)

func checkAnomalyThreshold(InternalConf *model.InternalConfSensor, recv float64) bool {
	if math.Abs(recv-*InternalConf.LastValue) >= InternalConf.Threshold {
		*InternalConf.LastValue = recv
		return true
	}
	*InternalConf.LastValue = recv
	return false
}

func checkAnomalyChange(InternalConf *model.InternalConfSensor, recv float64) bool {
	if recv != *InternalConf.LastValue {
		*InternalConf.LastValue = recv
		return true
	}
	*InternalConf.LastValue = recv
	return false
}

func checkTime(InternalConf *model.InternalConfSensor) bool {
	if *InternalConf.RemainTime == 0 {
		*InternalConf.RemainTime = float64(InternalConf.Timestep) * InternalConf.Interval
		return true
	} else {
		*InternalConf.RemainTime -= InternalConf.Interval
	}
	return false
}

func checkDataThreshold(InternalConf *model.InternalConfSensor, recv float64) (string, float64, bool) {
	if checkAnomalyThreshold(InternalConf, recv) || checkTime(InternalConf) {
		return InternalConf.Name, recv, true
	}
	return "", 0, false
}

func checkDataChange(InternalConf *model.InternalConfSensor, recv float64) (string, float64, bool) {
	if checkAnomalyChange(InternalConf, recv) || checkTime(InternalConf) {
		return InternalConf.Name, recv, true
	}
	return "", 0, false
}

//func checkServiceThreshold(InternalConf *model.InternalConfService, recv *model.RecvService) model.ResService {
//	res := model.ResService{}
//	sensors := map[string]float64{}
//	if InternalConf.Id == recv.ServiceId {
//		res.Id = InternalConf.Id
//		for idx := range InternalConf.Sensors {
//			if key, val, flag := checkDataThreshold(&InternalConf.Sensors[idx], recv.Sensors[idx]); flag {
//				sensors[key] = val
//			}
//		}
//	}
//	res.Sensors = sensors
//	return res
//}

func checkServiceThreshold(internalConfService *model.InternalConfService, recvService *model.RecvService) model.InternalService {
	res := model.InternalService{}
	res.Id = recvService.ServiceId
	sensors := map[string]float64{}
	for sensorName := range recvService.Service {
		for idx := range internalConfService.Sensors {
			if sensorName == internalConfService.Sensors[idx].Name {
				if key, val, flag := checkDataThreshold(&internalConfService.Sensors[idx], recvService.Service[sensorName]); flag {
					sensors[key] = val
				}
			}
		}
	}
	res.Sensors = sensors
	return res
}

func checkServiceChange(internalConfService *model.InternalConfService, recvService *model.RecvService) model.InternalService {
	res := model.InternalService{}
	res.Id = recvService.ServiceId
	sensors := map[string]float64{}
	for sensorName := range recvService.Service {
		for idx := range internalConfService.Sensors {
			if sensorName == internalConfService.Sensors[idx].Name {
				if key, val, flag := checkDataChange(&internalConfService.Sensors[idx], recvService.Service[sensorName]); flag {
					sensors[key] = val
				}
			}
		}
	}
	res.Sensors = sensors
	return res
}

func checkFieldThreshold(internalConfField *model.InternalConfField, recvField *model.RecvField) model.InternalField {
	res := model.InternalField{}
	res.Name = recvField.Name
	for recvServiceIdx := range recvField.Services {
		for internalServiceIdx := range internalConfField.Services {
			if recvField.Services[recvServiceIdx].ServiceId == internalConfField.Services[internalServiceIdx].Id {
				res.Services = append(res.Services, checkServiceThreshold(&internalConfField.Services[internalServiceIdx], &recvField.Services[recvServiceIdx]))
			}
		}
	}
	return res
}

func checkFieldChange(internalConfField *model.InternalConfField, recvField *model.RecvField) model.InternalField {
	res := model.InternalField{}
	res.Name = recvField.Name
	for recvServiceIdx := range recvField.Services {
		for internalServiceIdx := range internalConfField.Services {
			if recvField.Services[recvServiceIdx].ServiceId == internalConfField.Services[internalServiceIdx].Id {
				res.Services = append(res.Services, checkServiceChange(&internalConfField.Services[internalServiceIdx], &recvField.Services[recvServiceIdx]))
			}
		}
	}
	return res
}

func CheckMsg(internalConfigs map[int64]*model.InternalConfSchema, recvByteCh chan []byte, resCh chan model.InternalSchema, mode string, wg *sync.WaitGroup) {
	wg.Done()
	for {
		recvByte := <-recvByteCh
		recv := model.Recv{}
		if err := json.Unmarshal(recvByte, &recv); err != nil {
			log.Fatalf("cannot parse recieved message : %v", err)
		}

		internalConf := internalConfigs[recv.Header.SiteId]

		res := model.InternalSchema{}
		res.Header = recv.Header
		if mode == "threshold" {
			for recvFieldIdx := range recv.Fields {
				for internalFieldIdx := range internalConf.Fields {
					if recv.Fields[recvFieldIdx].Name == internalConf.Fields[internalFieldIdx].Name {
						res.Fields = append(res.Fields, checkFieldThreshold(&internalConf.Fields[internalFieldIdx], &recv.Fields[recvFieldIdx]))
					}
				}
			}
		} else if mode == "change" {
			for recvFieldIdx := range recv.Fields {
				for internalFieldIdx := range internalConf.Fields {
					if recv.Fields[recvFieldIdx].Name == internalConf.Fields[internalFieldIdx].Name {
						res.Fields = append(res.Fields, checkFieldChange(&internalConf.Fields[internalFieldIdx], &recv.Fields[recvFieldIdx]))
					}
				}
			}
		} else {
			panic("wrong detection mode")
		}

		resCh <- res
	}
}
