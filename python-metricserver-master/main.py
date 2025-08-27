from pkg import influx,timestep,configParse,netClient
import json,time,math
from apscheduler.schedulers.background import BlockingScheduler

def flatten_tuple(data):
    if isinstance(data, tuple):
        if len(data) == 0:
            return ()
        else:
            return flatten_tuple(data[0]) + flatten_tuple(data[1:])
    else:
        return (data,)

def queryIfdbCreateConfig(host,port,user,password,interval) :
    configs = []
    client = influx.createIfDBClient(host,port,user,password, None)
    dbs = influx.getDBs(client)
    client.close()

    # timestamp = int(time.time())-interval
    timestamp = 1695630219
    for db in dbs :
        client = influx.createIfDBClient(host,port,user,password, db)

        ms = influx.getMeasurements(client)
        meanQs = influx.createMeanQueries(ms,"service_id",timestamp)
        meanRes =[]
        for q in meanQs :
            meanRes.append(client.query(q))
        
        stdQs = influx.createStddevQueries(ms,"service_id",timestamp)
        stddevmeanRes =[]
        for q in stdQs :
            stddevmeanRes.append(client.query(q))
                
        res = []
        for fieldIdx in range(len(meanRes)) :
            field = {}
            for serviceKey in meanRes[fieldIdx].keys() :
                # Col Name 변경
                meanRes[fieldIdx][serviceKey].columns = meanRes[fieldIdx][serviceKey].columns.str.replace('mean_','')
                stddevmeanRes[fieldIdx][serviceKey].columns = stddevmeanRes[fieldIdx][serviceKey].columns.str.replace('stddev_','')
                # 연산 : stddev / mean, append stddev
                field[flatten_tuple(serviceKey)]= (stddevmeanRes[fieldIdx][serviceKey]/meanRes[fieldIdx][serviceKey]).fillna(0)._append((stddevmeanRes[fieldIdx][serviceKey]),ignore_index=True).to_dict(orient='list')
            res.append(field)    
        command = {}
        fielddevicelayer = []
        
        command["header"] = {"site_id":int(db),"timestamp":timestamp}    
        for fieldIdx in range(len(res)) :
            fieldCommand = {}
            fieldCommand['name']='field'+str(fieldIdx+1)
            services = []
            for meta in res[fieldIdx].keys():
                service = {}
                service['service_id'] = meta[-1]
                sensors = []
                for sensorName in res[fieldIdx][meta].keys():
                    sensor = {}
                    sensor['name'] = sensorName
                    sensor['timestep'] = timestep.decideTimestep(res[fieldIdx][meta][sensorName][0])
                    if math.isnan(res[fieldIdx][meta][sensorName][1]):
                        sensor['threshold'] = 0
                    else: 
                        sensor['threshold'] = round(res[fieldIdx][meta][sensorName][1],3)
                    
                    sensors.append(sensor)
                service["service"] = sensors
                services.append(service)
            fieldCommand['field'] = services
            fielddevicelayer.append(fieldCommand)
        command['fielddevicelayer'] = fielddevicelayer
        jsonstr = json.dumps(command)

        configs.append(jsonstr)
        client.close()
    return configs

def job(ifdbhost, ifdbport, ifdbuser, ifdbpw, interval,commandhost, commandport):
    configs = queryIfdbCreateConfig(ifdbhost,ifdbport,ifdbuser,ifdbpw, interval)
     
    for config in configs :
        netClient.sendCommand(commandhost,config,commandport)
        
def main() :
    path = configParse.getArg()

    conf = configParse.getConfig(path)
    ifdb = conf['influxdb']
    commandServer = conf['command']
    
    # args = [ifdb['host'],int(ifdb['port']),ifdb['user'],ifdb['password'],commandServer['interval'],commandServer['host'],int(commandServer['port'])]
    job(ifdb['host'],int(ifdb['port']),ifdb['user'],ifdb['password'],commandServer['interval'],commandServer['host'],int(commandServer['port']))


    # sched = BlockingScheduler()
    # sched.add_job(job,'interval', seconds=commandServer['interval'], id='test',args=args)
    # sched.start()

if __name__ == '__main__':
    
    main()