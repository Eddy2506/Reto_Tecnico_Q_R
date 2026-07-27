# Matrix Pipeline

Dos APIs colaborando: Go (Fiber) factoriza QR una matriz rectangular y Node (Express) calcula estadísticas sobre Q y R. El frontend en **Vue 3 + Vite** dispara el flujo completo. Todo corre con Docker Compose.

## Decisiones de diseño

El enunciado menciona *rotación* en un apartado y *factorización QR* en la funcionalidad requerida. Implementé **QR** porque:

1. Es el requerimiento explícito de la API en Go.
2. QR produce **dos matrices** (Q, R), lo que encaja con el plural del servicio de estadísticas y con el chequeo “si alguna matriz es diagonal”.
3. Una rotación devolvería una sola matriz y dejaría ambiguo el contrato Node.

Otras decisiones:

| Tema | Elección |
|------|----------|
| Orquestación | Go es el entrypoint: valida, factoriza, llama a Node con el mismo JWT y agrega la respuesta |
| Auth | JWT HS256 compartido (`JWT_SECRET` / `JWT_ISSUER`) |
| QR | `gonum` (maduro, correcto, sin reinventar álgebra lineal) |
| Diagonal | Off-diagonales ≈ 0 con epsilon configurable; vale para rectangulares |
| Forma de matriz | QR con `gonum` exige **filas ≥ columnas** (alta o cuadrada). Anchas → 400 explícito |
| Deploy | Docker Compose en VPS o cualquier host con Docker |

## Arquitectura

```
Cliente / Frontend
        │  POST /api/v1/matrix/qr  (+ Bearer)
        ▼
   go-api (Fiber :8080)
        │  QR(A) → Q, R
        │  POST /api/v1/stats  (+ Bearer)
        ▼
   node-api (Express :3000)
        │  max, min, avg, sum, diagonal
        ▼
   Respuesta unificada { q, r, stats }
```

## Estructura

```
go-api/        Fiber + gonum + JWT
node-api/      Express + stats + JWT
frontend/      Vue 3 + Vite (nginx sirve el build y proxea /api → go-api)
docker-compose.yml
```

## API

### Auth (Go)

`POST /api/v1/auth/token`

```json
{ "username": "demo", "password": "demo1234" }
```

### QR pipeline (Go, protegido)

`POST /api/v1/matrix/qr`

```json
{ "matrix": [[12, -51, 4], [6, 167, -68], [-4, 24, -41]] }
```

Respuesta:

```json
{
  "q": [[...]],
  "r": [[...]],
  "stats": {
    "max": 0,
    "min": 0,
    "average": 0,
    "sum": 0,
    "has_diagonal": true,
    "diagonal_matrices": ["R"]
  }
}
```

### Stats (Node, protegido)

`POST /api/v1/stats`

```json
{
  "matrices": {
    "Q": [[1, 0], [0, 1]],
    "R": [[2, 3], [0, 4]]
  }
}
```

### Health

- Interno (Compose): `go-api:8080/health`, `node-api:3000/health`
- Público: solo el frontend (NPM / puerto host)

## Cómo correr

```bash
cp .env.example .env
docker compose up --build -d
```

Servicios:

| Servicio | Acceso |
|----------|--------|
| Frontend | http://localhost:5183 (único puerto público) |
| Go API | solo red Docker → vía frontend `/api` |
| Node API | solo red Docker → llamada desde Go |

Credenciales demo: `demo` / `demo1234` (cambiar en `.env` antes de exponer el VPS).

### Frontend en local (Vue)

```bash
cd frontend
npm install
npm run dev
```

Vite queda en `http://localhost:5173` y proxea `/api` a Go (`:8080`). Con Compose, el frontend en `:5183` sirve el build y proxea `/api`.

Rutas del frontend:

- `/login` — autenticación JWT
- `/` — pipeline QR (protegida; redirige a login si no hay sesión)

Ejemplo rápido con curl (vía frontend / proxy):

```bash
TOKEN=$(curl -s -X POST http://localhost:5183/api/v1/auth/token \
  -H "Content-Type: application/json" \
  -d '{"username":"demo","password":"demo1234"}' | jq -r .access_token)

curl -s -X POST http://localhost:5183/api/v1/matrix/qr \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"matrix":[[1,2],[3,4],[5,6]]}' | jq
```


## Tests

```bash
# Node
cd node-api && npm install && npm test

# Go (local o vía Docker)
cd go-api && go test ./...
```

CI en `.github/workflows/ci.yml`: tests de ambas APIs + `docker compose build`.

## Deploy en VPS (Nginx Proxy Manager)

En el VPS (puertos libres respecto a tus otros hosts: 5182, 8080, 8081):

```bash
cd /home/proyectos/Reto_Tecnico_Q_R
git pull
cp .env.example .env
# editar JWT_SECRET y AUTH_PASSWORD
nano .env
docker compose up --build -d
docker compose ps
```

`.env` recomendado:

```env
FRONTEND_PORT=5183
JWT_SECRET=pon-un-secreto-largo-y-aleatorio
AUTH_PASSWORD=clave-fuerte
```

En [Nginx Proxy Manager](http://167.86.107.175:81/nginx/proxy) → **Add Proxy Host**:

| Campo | Valor |
|-------|--------|
| Domain Names | `matrix.initdev.online` (o el subdominio que crees) |
| Scheme | `http` |
| Forward Hostname / IP | `167.86.107.175` |
| Forward Port | `5183` |
| Websockets Support | opcional |
| SSL | Request new Let's Encrypt certificate |
| Force SSL | sí |

DNS: crea un registro **A** `matrix.initdev.online` → `167.86.107.175`.

Solo necesitas **un** Proxy Host (el frontend). Go y Node no se publican: el nginx del frontend ya reenvía `/api` a Go, y Go habla con Node por la red Docker.

Checklist post-deploy:

1. Cambiar `JWT_SECRET` y password demo.
2. Verificar `/health` de ambos servicios.
3. Probar login + pipeline desde el frontend.
4. Confirmar `docker compose ps` en healthy.

## Escalabilidad (sin over-engineering)

- Servicios sin estado: se pueden replicar detrás de un load balancer.
- Timeouts explícitos en el cliente HTTP de Go hacia Node.
- Healthchecks nativos en Compose para reinicios y readiness.
- Separación handler/service facilita cambiar el motor QR o el transporte sin tocar el contrato HTTP.

## Qué quedó fuera a propósito

- Identity provider real (Auth0/Keycloak): el JWT demo alcanza para el alcance del reto.
- Persistencia: el flujo es puro request/response.
- Kubernetes: Compose cubre el requisito de contenedores y despliegue multi-servicio.
