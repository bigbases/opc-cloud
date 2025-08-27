# OPC-CLOUD Edge Controller
## Prerequests
1. Golang > 1.21
## Execution Flow
1. Receive data from sensors or opcua server through socket.
2. Apply proposed transferring method
3. Reconstruct processed data into JSON
4. Publish them to the RabbitMQ
5. Management information of grid is directly transferred to the PostgreSQL with long cycle or immediately if there is a change
## Configuration
**Configuration File Location:** ```./config/server.config``` </br>
- RabbitMQ: RabbitMQ connection information to transferr processed messages
    - host: RabbitMQ host
    - user: RabbitMQ user name
    - password: RabbitMQ password
    - port: RabbitMQ port
    - vhost: RabbitMQ vhost
    - queue: RabbitMQ queue to publish messages
- Postgres: PostgreSQL connection informtaion to send management informations
    - host: PostgreSQL host
    - user: PostgreSQL user
    - passowrd: PostgreSQL password
    - port: PostgreSQL port
    - db: PostgreSQL database name to store management information
    - ssl: SSL configuration of PostgreSQL
- Server: Edge controller configurations
    - sensor_port: Port to recieve sensor data
    - mode: threshold-based transferring control mode, threshold is proposed normal threshold method, change is zero-threshold, default is the bais periodic traansferr method which sends data every seconds.
    - interval: Length of cycle to transferr management information, unit is **seconds**
    - config_port: Port to recieve new configurations from intermediate server
- Command: Intermediate server connection informtaion
    - host: Intermediate server host
    - port: Intermediate server port
- Path: Path of other configuration files
    - schema: Path of transferring control configuration file
    - gridinfo: Path of grid management information file
## How-to
1. Build code: ``cd cmd && go build -o edge-controller``
2. Run execution file: ``./edge-controller``

