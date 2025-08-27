package core

import (
	"github.com/11im/go-rand-gen/constants"
	"github.com/11im/go-rand-gen/model"
	"math/big"
	"math/rand"
	"time"
)

func genDefaultRand(sensor *model.DefaultSensor) float64 {
	rand.Seed(time.Now().UnixNano())
	var res float64
	anom := rand.Float64()
	if anom >= sensor.Anomaly {
		res, _ = new(big.Float).SetPrec(3).SetMode(big.ToNearestEven).SetFloat64(rand.NormFloat64()*sensor.Std + sensor.Mean).Float64()
	} else {
		res = genAnomaly(sensor.Std, sensor.Mean, constants.AnomalyRatio)
	}
	if res < 0 {
		return 0
	}
	return res
}

func genDiscreteRand(sensor *model.DiscreteSensor) float64 {
	rand.Seed(time.Now().UnixNano())
	var res float64
	anom := rand.Float64()
	if anom >= sensor.Anomaly {
		idx := rand.Intn(len(sensor.ValueSlice))
		res = sensor.ValueSlice[idx]
	} else {
		res = genAnomaly(sensor.Std, sensor.Mean, constants.AnomalyRatio)
	}

	return res
}

func genStairRand(sensor *model.StairSensor) float64 {
	rand.Seed(time.Now().UnixNano())
	var res, dif, flag float64
	anom := rand.Float64()

	if rand.NormFloat64() >= 0 {
		flag = 1
	} else {
		flag = -1
	}

	if anom >= sensor.Anomaly {
		if *sensor.RemainStep > 0 {
			*sensor.RemainStep -= 1
			onstair := flag * rand.Float64() * sensor.OnStairRatio
			dif, _ = new(big.Float).SetPrec(3).SetMode(big.ToNearestEven).SetFloat64(rand.NormFloat64() * (sensor.Std * onstair)).Float64()
			res = *sensor.LastVal + dif
		} else {
			*sensor.RemainStep = rand.Intn(sensor.MaxStepDuration)
			step := flag*rand.Float64()*sensor.StepRatio + sensor.OnStairRatio
			dif, _ = new(big.Float).SetPrec(3).SetMode(big.ToNearestEven).SetFloat64(rand.NormFloat64() * (sensor.Std * step)).Float64()
			res = *sensor.LastVal + dif
			*sensor.LastVal += dif
		}
		if res < 0 {
			*sensor.LastVal = 0
			res = 0
			return 0
		}
	} else {
		res = genAnomaly(sensor.Std, sensor.Mean, constants.AnomalyRatio)
	}
	return res
}

func genCumulateRand(sensor *model.CumulateSensor) float64 {
	rand.Seed(time.Now().UnixNano())
	var res float64

	dif, _ := new(big.Float).SetPrec(3).SetMode(big.ToNearestEven).SetFloat64(rand.NormFloat64() * sensor.Std).Float64()
	if dif < 0 {
		dif = 0
	}
	*sensor.LastVal += dif

	res = *sensor.LastVal
	return res
}

func genAnomaly(std, mean, ratio float64) float64 {
	rand.Seed(time.Now().UnixNano())
	res, _ := new(big.Float).SetPrec(3).SetMode(big.ToNearestEven).SetFloat64(rand.NormFloat64() * (((rand.NormFloat64() * std) * ratio) + mean)).Float64()
	if res < 0 {
		return 0
	}
	return res
}

func genService(service *model.Service) *model.ResService {
	res := &model.ResService{}
	for i := range service.Discrete {
		discreteSensor := service.Discrete[i]
		resSensor := &model.ResSensor{}
		resSensor.Name = discreteSensor.Name
		resSensor.Value = genDiscreteRand(&discreteSensor)
		res.Sensors = append(res.Sensors, *resSensor)
	}
	for i := range service.Stair {
		stairSensor := service.Stair[i]
		resSensor := &model.ResSensor{}
		resSensor.Name = stairSensor.Name
		resSensor.Value = genStairRand(&stairSensor)
		res.Sensors = append(res.Sensors, *resSensor)
	}
	for i := range service.Default {
		defaultSensor := service.Default[i]
		resSensor := &model.ResSensor{}
		resSensor.Name = defaultSensor.Name
		resSensor.Value = genDefaultRand(&defaultSensor)
		res.Sensors = append(res.Sensors, *resSensor)
	}
	for i := range service.Cumulate {
		cumulateSensor := service.Cumulate[i]
		resSensor := &model.ResSensor{}
		resSensor.Name = cumulateSensor.Name
		resSensor.Value = genCumulateRand(&cumulateSensor)
		res.Sensors = append(res.Sensors, *resSensor)
	}
	res.ServiceId = service.ServiceId
	return res
}

func GenField(field *model.Field) *model.ResField {
	res := &model.ResField{}
	res.Name = field.Name
	for i := range field.Services {
		service := field.Services[i]
		serv := genService(&service)
		res.Services = append(res.Services, *serv)
	}
	return res
}

func UpdateStd(schema *model.Schema, variation float64) {
	ratio := 1 + variation
	for fieldIdx, _ := range schema.Fields {
		for serviceIdx, _ := range schema.Fields[fieldIdx].Services {
			for stairIdx, _ := range schema.Fields[fieldIdx].Services[serviceIdx].Stair {
				schema.Fields[fieldIdx].Services[serviceIdx].Stair[stairIdx].Std *= ratio
			}
			for defaultIdx, _ := range schema.Fields[fieldIdx].Services[serviceIdx].Default {
				schema.Fields[fieldIdx].Services[serviceIdx].Default[defaultIdx].Std *= ratio
			}
			for cumulateIdx, _ := range schema.Fields[fieldIdx].Services[serviceIdx].Cumulate {
				schema.Fields[fieldIdx].Services[serviceIdx].Cumulate[cumulateIdx].Std *= ratio
			}
		}
	}
}
