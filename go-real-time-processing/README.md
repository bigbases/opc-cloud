# OPC-CLOUD Real Time Computing Engine
## Prerequests
1. Golang > 1.21
## Execution Flow
1. Consume raw data messages from kafka cluster.
2. Parse raw data messages and decompose them into smaller granularity(field level).
3. (optional) Apply proposed transferring control method.
4. Produce processed messages to Kafka cluster.
## Configuration
**Configuration File Location:** ```./config/server.config``` </br>
- Producer: Configuration about Kafka Producer
    - topic: Kafka topic to produce processed messages
    - hosts: Kafka hosts, delimeted by ``,``
    - number: Number of Goroutines to produce messages
- Consumer: Configuration about Kafka Consumer
    - topic: Kafka topic to consume raw data messages
    - hosts: Kafka hosts, delimeted by ``,``
    - number: Number of Goroutines to consume messages. Can't bigger than the number og target topic partition
    - group: Name of consumer group
- Server: Need when using central transferring control mode
    - schema: Transferring control configuration of each site
    - mode: threshold-based transferring control mode, threshold is proposed normal threshold method, change is zero-threshold, default is the bais periodic traansferr method which sends data every seconds.
## How-to
1. Build code: ``cd cmd && go build -o rtc``
2. Run execution file: ``./rtc``

