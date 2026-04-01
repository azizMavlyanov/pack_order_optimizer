# Pack Order Optimizer

A full-stack application that calculates the optimal pack combination for a given order quantity. Built with a **Go** backend, **React** frontend, and **Redis** for persistence.

---

## 📋 Prerequisites

| Tool             | Version  | Install guide                        |
|------------------|----------|--------------------------------------|
| **Docker**       | ≥ 24.x   | https://docs.docker.com/get-docker/  |
| **Docker Compose** | ≥ 2.x (included with Docker Desktop) | https://docs.docker.com/compose/install/ |

> **Note:** If you are on macOS or Windows, installing [Docker Desktop](https://www.docker.com/products/docker-desktop/) gives you both Docker and Docker Compose out of the box.

---

## 🚀 Getting Started

### 1. Clone the repository

```bash
git clone <your-repo-url>
cd pack_order_optimizer
```

### 2. Start the entire stack

```bash
docker compose up --build
```

This single command builds and starts **three services**:

| Service      | Description                     | URL                          |
|--------------|---------------------------------|------------------------------|
| **frontend** | React SPA served by Nginx       | http://localhost:3000         |
| **backend**  | Go REST API                     | http://localhost:8080         |
| **redis**    | Redis 7 (data persistence)      | `localhost:6379`             |

The frontend proxies all `/api/*` requests to the backend automatically via Nginx, so you only need to open **http://localhost:3000** in your browser. Please do not forget to submit the changes that you have done with pack-sizes (add/revmove) by clicking the "Submit pack sizes change" button!!!

### 3. Verify it's running

```bash
# Health check (backend)
curl http://localhost:8080/health

# Or simply open http://localhost:3000 in your browser
```

### 4. Stop the stack

```bash
docker compose down
```

To also remove persisted Redis data:

```bash
docker compose down -v
```

---

## ⚙️ Configuration

The backend is configured via environment variables defined in `docker-compose.yml`:

| Variable              | Default                  | Description                          |
|-----------------------|--------------------------|--------------------------------------|
| `APP_PORT`            | `8080`                   | Port the backend listens on          |
| `REDIS_ADDR`          | `redis:6379`             | Redis connection address             |
| `REDIS_PASSWORD`      | `""`                     | Redis password (empty = no auth)     |
| `REDIS_DB`            | `0`                      | Redis database number                |
| `DEFAULT_PACK_SIZES`  | `250,500,1000,2000,5000` | Comma-separated default pack sizes   |

---

## 📌 API Reference

**Base URL:** `http://localhost:8080`

### 🩺 Health Check

```bash
curl http://localhost:8080/health
```

```json
{ "status": "ok" }
```

### 📦 Get Pack Sizes

```bash
curl http://localhost:8080/api/v1/pack-sizes
```

```json
{ "pack_sizes": [250, 500, 1000, 2000, 5000] }
```

### ➕ Add Pack Size

```bash
curl -X POST http://localhost:8080/api/v1/pack-sizes \
  -H "Content-Type: application/json" \
  -d '{"size": 750}'
```

```json
{ "pack_sizes": [250, 500, 750, 1000, 2000, 5000] }
```

### ✏️ Replace All Pack Sizes

```bash
curl -X PUT http://localhost:8080/api/v1/pack-sizes \
  -H "Content-Type: application/json" \
  -d '{"pack_sizes": [300, 700, 1200]}'
```

```json
{ "pack_sizes": [300, 700, 1200] }
```

### ❌ Remove Pack Size

```bash
curl -X DELETE http://localhost:8080/api/v1/pack-sizes/700
```

```json
{ "pack_sizes": [300, 1200] }
```

### 🧮 Calculate Optimal Pack Combination

```bash
curl -X POST http://localhost:8080/api/v1/calculate \
  -H "Content-Type: application/json" \
  -d '{"items": 12001}'
```

```json
{
  "requested_items": 12001,
  "total_items_shipped": 12250,
  "overfill": 249,
  "total_packs": 4,
  "breakdown": [
    { "size": 5000, "quantity": 2 },
    { "size": 2000, "quantity": 1 },
    { "size": 250, "quantity": 1 }
  ]
}
```

---

## ⚠️ Error Handling

```bash
curl -X POST http://localhost:8080/api/v1/calculate \
  -H "Content-Type: application/json" \
  -d '{"items": 0}'
```

```json
{ "error": "invalid order quantity" }
```

---

## 🏗️ Project Structure

```
pack_order_optimizer/
├── docker-compose.yml          # Orchestrates all services
├── backend/
│   ├── Dockerfile              # Multi-stage Go build
│   ├── cmd/api/main.go         # Entry point
│   └── internal/               # Application & domain logic
├── frontend/
│   ├── Dockerfile              # Multi-stage Node build + Nginx
│   ├── nginx.conf              # Proxies /api to backend
│   └── src/                    # React application
└── README.md
```

---

## 📍 Notes

- Default pack sizes (`250, 500, 1000, 2000, 5000`) are seeded on first run
- Redis data is persisted in a Docker volume (`redis_data`)
- All API requests/responses use JSON
- The frontend Nginx server reverse-proxies `/api/*` requests to the backend, so CORS is not needed
