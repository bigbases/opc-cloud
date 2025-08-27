# OPC-CLOUD Metric Engine
## Prerequests
1. Python > 3.10.12
## Execution Flow
1. Receive collected data from database
2. Calculate CV[(standard deviation) / (mean)] for each sensor
3. Define frequency configuration based on the calculated CV
4. Define threshold configuration based on the standard deviation
5. Contruct configurations for each site, combining 3) and 4)
6. Send them to the Intermediate Server
## Configuration
**Configuration File Location:** ```./config/metric.ini``` </br>
- Command: Intermediate server information
    - host: Intermediate server host
    - port: Intermediate server port
    - interval: Length of cycle to define new configurations
- Influxdb: InfluxDB information
    - host: InfluxDB host
    - port: InfluxDB port
    - user: InfluxDB user
    - passowrd: InfluxDB password
## How-to
1. Run script: ``python3 main.py``

