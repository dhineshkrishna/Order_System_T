[React Frontend]
        |
        | 1. Login → receive JWT
        | 2. Send requests with "Authorization: Bearer <JWT>"
        v
+--------------------+
|   Gateway Service  |  <-- AuthN (JWT validation) & AuthZ (role check)
|  (REST → gRPC)     |
|--------------------|
| - Validate JWT     |
| - Extract userID   |
| - Check permissions|
| - Inject metadata  |
+--------------------+
        |
        | gRPC call with user metadata
        v
+--------------------+       +-----------------------+
|  Order Service     |       | Inventory Service     |
|--------------------|       |----------------------|
| - Business logic   |       | - Reduce/check stock |
| - Optional AuthZ   |<------| (check user context) |
| - Produce Kafka    |       |                      |
+--------------------+       +----------------------+
        |
        | Kafka async event: "order_created"
        v
+--------------------+
| Worker Service     |
|--------------------|
| - Consume Kafka    |
| - Update Order DB  |
| - No Auth needed   |
+--------------------+
        |
        v
+--------------------+
| MySQL Database     |
|--------------------|
| - Orders table     |
| - Inventory table  |
+--------------------+
        ^
        |
(Inventory service also reads/writes inventory table)


| Service               | Type                               | Responsibility                                   | Communication |
| --------------------- | ---------------------------------- | ------------------------------------------------ | ------------- |
| **Gateway**           | Microservice                       | REST → gRPC for frontend                         | HTTP/gRPC     |
| **Order Service**     | Microservice                       | Create orders, produce Kafka events              | gRPC / Kafka  |
| **Inventory Service** | Microservice                       | Check/reduce stock for products                  | gRPC          |
| **Worker Service**    | Microservice                       | Consume Kafka events → update order status in DB | Kafka         |
| **MySQL**             | Database (not microservice)        | Store orders + inventory                         | SQL           |
| **Kafka + Zookeeper** | Messaging infra (not microservice) | Asynchronous communication                       | TCP           |

docker-compose up --build