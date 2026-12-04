# Microservicios en Local (Docker Compose) y AWS (ECS Fargate + DynamoDB)

Arquitectura de 4 microservicios independientes con soporte dual mediante `DB_TYPE=sqlite` (local) y `DB_TYPE=dynamodb` (AWS).

## Microservicios y Puertos
- **Users API (Python/FastAPI):** Puerto `8000` -> Tabla `users_table`
- **Auth API (Java):** Puerto `8001` -> Tabla `auth_table`
- **Orders API (Go):** Puerto `8002` -> Tabla `orders_table`
- **Products API (Node.js):** Puerto `8003` -> Tabla `products_table`

## Ejecucion Local
```bash
docker compose up -d --build
docker compose ps
```

## Despliegue en AWS (us-east-1)
- **DynamoDB:** 4 tablas independientes con clave de particion `id` (String).
- **ECR + ECS Fargate:** Cluster `microservicios-cluster` con rol IAM `ecs-microservicios-role` y variables `DB_TYPE=dynamodb` y `AWS_REGION=us-east-1`.
