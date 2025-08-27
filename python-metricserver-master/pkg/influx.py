from influxdb import InfluxDBClient, DataFrameClient

def createIfDBClient(host, port, user, password, database) :
    client = DataFrameClient(host=host, port=port, username=user, password=password, database=database)
    return client
        
def getMeasurements(client:DataFrameClient):
    msList = [list(m.values())[0] for m in client.get_list_measurements()]
    return msList

def getDBs(client:DataFrameClient):
    dbList = [list(db.values())[0] for db in client.get_list_database() if list(db.values())[0] not in  ['_internal','telegraf']]
    return dbList

def getTags(client:DataFrameClient, measurement:str):
    Q = "show TAG KEYS from "+ measurement
    tagList = [list(tag.values())[0] for tag in list(client.query(query=Q))[0]]
    return tagList

def createMeanQueries(msList:list, tag:str, timestamp):
    queryList =["select mean(*) from {0} where time >= {1} group by {2}".format(ms,timestamp,tag) for ms in msList]
    return queryList

def createStddevQueries(msList:list, tag:str, timestamp):
    queryList =["select stddev(*) from {0} where time >= {1} group by {2}".format(ms,timestamp,tag) for ms in msList]
    return queryList