# OPC-CLOUD OPC UA Sensor Data Generator
## Prerequests
1. Golang > 1.21
## Execution Flow
1. Read data schema.
2. Generate data based on the schema.
3. Construct data into JSON.
4. Trnasmit them to Edge Controller every configured interval.
## Configuration
**Configuration File Location:** ```./config/server.config``` </br>
- Randgen: Configuration of generator
    - mode: Generation mode, **local** mode stores data in local path and **remote** mode sends generated data to the configured path
    - schema: Generation data schema path
    - interval: Generation intervals
    - ratio: Value multiplied when generate anomalies
- Randgen.Local: Local mode configurations
    - path: Local path to store generated data
    - Count: Generation count
- Randgen.Remote
    - host: Host to send generated data
    - port: Port of the host to send generated data
## Data Schema
**Schema Configuration File Location:** ```./config/data.json```
- header: Contains Site id
- fielddevicelayer: Array of services. service is a bundle of sensors attachted in one device
    - services: Array of type of sensors. each sensor has name, mean, std, anomaly ratio
## How-to
1. Build code: ``cd cmd && go build -o generator``
2. Run execution file: ``./generator``

