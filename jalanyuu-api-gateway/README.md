# jalanyuu-api-gateway

Single-entrypoint Reverse Proxy (`Port 8080`) untuk meneruskan seluruh request `/api/v1/*` dari `fe-jalanyuu` ke masing-masing microservice (`8081`–`8085`).

## Endpoints
- `GET /health`
- `GET /services`
- `ANY /api/v1/*` → diteruskan ke service terkait
