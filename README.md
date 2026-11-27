# Arquitectura de Microservicios Multilenguaje

## Requisitos previos
- Docker y Docker Compose instalados.

## Instrucciones de ejecución
1. Ubícate en la raíz del proyecto.
2. Ejecuta el comando para construir y levantar toda la arquitectura:
   `docker-compose up -d --build`
3. Para detener la arquitectura conservando los datos:
   `docker-compose down`

## Endpoints para probar (Puedes usar Postman o cURL)
- **Users API (Python) - Port 8000:** `POST http://localhost:8000/users` (JSON: nombre, correo, password)
- **Auth API (Java) - Port 8001:** `POST http://localhost:8001/login` (JSON: admin, 1234)
- **Orders API (Go) - Port 8002:** `POST http://localhost:8002/orders` (JSON: fecha, estado, datos)
- **Products API (JS) - Port 8003:** `POST http://localhost:8003/products` (JSON: nombre, precio, descripcion, stock)