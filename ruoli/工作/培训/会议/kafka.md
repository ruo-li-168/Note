![](assets/Pasted_image_20250805092658.png)
![](assets/Pasted_image_20250805092815.png) ![](assets/Pasted_image_20250805094256.png)
![](assets/Pasted_image_20250805094734.png)
docker run -d --name kafka  -p 9092:9092  --link zookeeper:zookeeper  -e KAFKA_BROKER_ID=1  -e KAFKA_LISTENERS=PLAINTEXT://:9092  -e KAFKA_ADVERTISED_LISTENERS=PLAINTEXT://localhost:9092  -e KAFKA_ZOOKEEPER_CONNECT=zookeeper:2181  -e ALLOW_PLAINTEXT_LISTENER=yes  bitnami/kafka:latest