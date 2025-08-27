# OPC-CLOUD Intermediate Server
## Prerequests
1. Golang > 1.21
## Execution Flow
1. Receive connetion information of each sites when they initiate
2. Store them and manage them in-memory hashmap
3. If Metric Engine sends new configuration file of each site along with thier site ID, store them in disk
4. Transferr new configuration file for each site through the information in hashmap and wait for the reply
5. Once the Edge Controllers apply new configuration, then return the configuration to the Intermediate Server
6. If the configurations of the Edge Controller differs from the one from the Metric Engine or Time-out occurs, repeat 4) until all sites success

## Configuration
**Configuration File Location:** ```./config/server.config``` </br>
- RabbitMQ: RabbitMQ connection information to transferr processed messages
    - serverPort: Intermediate server port
    - clientPort: Edge Controller configuation port
    - schemaPath: Path to store the configuration file from the Metric Engine
    - gridCofigPath: Path to store the configuration file from the Edge Controllders
## How-to
1. Build code: ``cd cmd && go build -o intermediate-server``
2. Run execution file: ``./intermediate-server``

