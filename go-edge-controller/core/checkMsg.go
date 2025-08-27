package core

import (
	"math"

	"github.com/11im/go-preprocess-amqp/model"
)

func checkAnomalyThreshold(conf *model.ConfigSensor, recv model.RecvSensor) bool {
	if math.Abs(recv.Value-*conf.LastValue) >= conf.Threshold {
		*conf.LastValue = recv.Value
		return true
	}
	*conf.LastValue = recv.Value
	return false
}

func checkAnomalyChange(conf *model.ConfigSensor, recv model.RecvSensor) bool {
	if recv.Value != *conf.LastValue {
		*conf.LastValue = recv.Value
		return true
	}
	*conf.LastValue = recv.Value
	return false
}

func checkTime(conf *model.ConfigSensor) bool {
	if *conf.RemainTime == 0 {
		*conf.RemainTime = float64(conf.Timestep) * conf.Interval
		return true
	} else {
		*conf.RemainTime -= conf.Interval
	}
	return false
}

func checkDataThreshold(conf *model.ConfigSensor, recv model.RecvSensor) (string, float64, bool) {
	if checkAnomalyThreshold(conf, recv) || checkTime(conf) {
		return recv.Name, recv.Value, true
	}
	return "", 0, false
}

func checkDataChange(conf *model.ConfigSensor, recv model.RecvSensor) (string, float64, bool) {
	if checkAnomalyChange(conf, recv) || checkTime(conf) {
		return recv.Name, recv.Value, true
	}
	return "", 0, false
}

func checkServiceThreshold(conf *model.ConfigService, recv model.RecvService) model.ResService {
	res := model.ResService{}
	sensors := map[string]float64{}
	if conf.Id == recv.ServiceId {
		res.Id = conf.Id
		for idx := range conf.Sensors {
			if key, val, flag := checkDataThreshold(&conf.Sensors[idx], recv.Sensors[idx]); flag {
				sensors[key] = val
			}
		}
	}
	res.Sensors = sensors
	return res
}

func checkServiceChange(conf *model.ConfigService, recv model.RecvService) model.ResService {
	res := model.ResService{}
	sensors := map[string]float64{}
	if conf.Id == recv.ServiceId {
		res.Id = conf.Id
		for idx := range conf.Sensors {
			if key, val, flag := checkDataChange(&conf.Sensors[idx], recv.Sensors[idx]); flag {
				sensors[key] = val
			}
		}
	}
	res.Sensors = sensors
	return res
}

func checkServiceDefault(conf *model.ConfigService, recv model.RecvService) model.ResService {
	res := model.ResService{}
	sensors := map[string]float64{}
	if conf.Id == recv.ServiceId {
		res.Id = conf.Id
		for idx := range conf.Sensors {
			sensors[recv.Sensors[idx].Name] = recv.Sensors[idx].Value
		}
	}
	res.Sensors = sensors
	return res
}

func checkFieldThreshold(conf *model.ConfigField, recv model.RecvField) model.ResField {
	res := model.ResField{}
	if conf.Name == recv.Name {
		res.Name = conf.Name
		for idx := range conf.Services {
			service := checkServiceThreshold(&conf.Services[idx], recv.Services[idx])
			res.Services = append(res.Services, service)
		}
	}
	return res
}

func checkFieldChange(conf *model.ConfigField, recv model.RecvField) model.ResField {
	res := model.ResField{}
	if conf.Name == recv.Name {
		res.Name = conf.Name
		for idx := range conf.Services {
			service := checkServiceChange(&conf.Services[idx], recv.Services[idx])
			res.Services = append(res.Services, service)
		}
	}
	return res
}

func checkFieldDefault(conf *model.ConfigField, recv model.RecvField) model.ResField {
	res := model.ResField{}
	if conf.Name == recv.Name {
		res.Name = conf.Name
		for idx := range conf.Services {
			service := checkServiceDefault(&conf.Services[idx], recv.Services[idx])
			res.Services = append(res.Services, service)
		}
	}
	return res
}

func CheckMsg(conf *model.ConfigSchema, recv model.RecvSchema, mode string) model.ResSchema {
	res := model.ResSchema{}
	if conf.Header.SiteId == recv.Header.SiteId {
		if mode == "threshold" {
			res.Header = recv.Header
			for idx := range conf.Fields {
				res.Fields = append(res.Fields, checkFieldThreshold(&conf.Fields[idx], recv.Fields[idx]))
			}
		} else if mode == "change" {
			res.Header = recv.Header
			for idx := range conf.Fields {
				res.Fields = append(res.Fields, checkFieldChange(&conf.Fields[idx], recv.Fields[idx]))
			}
		} else if mode == "default" {
			res.Header = recv.Header
			for idx := range conf.Fields {
				res.Fields = append(res.Fields, checkFieldDefault(&conf.Fields[idx], recv.Fields[idx]))
			}
		} else {
			return res
		}
	}
	return res
}
