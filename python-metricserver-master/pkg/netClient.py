from socket import *

def sendCommand(host,command:str, port:int) :
    client = socket(AF_INET, SOCK_STREAM)
    client.connect((host, port))
    
    client.send(command.encode("utf-8"))
    return