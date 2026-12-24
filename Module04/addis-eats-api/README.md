# Addis Eats API

Addis Eats is a food-delivery REST API for Addis Ababa serving three roles: customers, couriers, and restaurants. This capstone implements the Go backend track reading sheets (Days 51–58, 61–64, and 70–73) using Go's standard library and a few packages.

## Running It

```bash
go mod tidy
export JWT_SECRET="$(openssl rand -hex 32)"
export ALLOWED_ORIGINS="http://localhost:3000"
go run -race ./cmd/api
```

Seeded accounts (development only — `ENV=development`):

| Role | Name | Phone | Password | User ID |
| --- | --- | --- | --- | --- |
| `customer` | Almaz | `0911223344` | `almaz-pass-123` | `u-almaz` |
| `courier` | Dawit | `0922334455` | `dawit-pass-123` | `u-dawit` |
| `restaurant` | Kategna | `0933445566` | `kategna-pass-123` | `u-kategna` |

A second restaurant (`u-yod`, Yod Abyssinia) owns dishes in the seed data so you can test cross-restaurant 404 refusals.

## Configuration

| Variable | Required | Default | Purpose |
| --- | --- | --- | --- |
| `PORT` | No | `8080` | TCP port to listen on |
| `ENV` | No | `development` | Enables seed data when set to `development` |
| `JWT_SECRET` | Yes | — | HS256 signing key; server refuses to start if missing |
| `ALLOWED_ORIGINS` | Yes | — | Comma-separated exact CORS origins; server refuses to start if missing |
| `UPLOAD_DIR` | No | `./uploads` | Directory for dish images (created on startup) |
| `MAX_UPLOAD_BYTES` | No | `5242880` | Maximum upload request size (5 MB) |

## API Endpoints

| Method | Path | Access | Purpose |
| --- | --- | --- | --- |
| `GET` | `/v1/healthcheck` | public | Liveness check |
| `POST` | `/v1/auth/login` | public | Exchange phone + password for token pair (5/min limit) |
| `POST` | `/v1/auth/refresh` | public | Rotate single-use refresh token |
| `GET` | `/v1/dishes` | public | List dishes (`fasting`, `available`, `sort`, `page`, `limit`) |
| `GET` | `/v1/dishes/{id}` | public | Fetch one dish |
| `GET` | `/v1/dishes/{id}/image` | public | Serve verified dish image safely by dish ID |
| `POST` | `/v1/dishes` | restaurant | Add a dish to the restaurant's menu |
| `PATCH` | `/v1/dishes/{id}` | restaurant | Update own dish (404 for another restaurant's dish) |
| `POST` | `/v1/dishes/{id}/image` | restaurant | Upload JPEG, PNG, or WebP for own dish |
| `POST` | `/v1/orders` | customer | Place an order with server-computed totals in santim |
| `GET` | `/v1/orders` | authed | List own orders, scoped by role from token claims |
| `GET` | `/v1/orders/{id}` | authed | Fetch one order if permitted (404 otherwise) |
| `PATCH` | `/v1/orders/{id}` | authed | Move order status through the transition table |

### Response Envelope

Success (single resource):

```json
{ "data": { "id": "d-1", "name": "Shiro", "price_santim": 12000 } }
```

Success (collection):

```json
{
  "data": [],
  "meta": { "page": 1, "limit": 20, "total": 0, "total_pages": 0 }
}
```

Failure:

```json
{
  "error": {
    "message": "the request was not valid",
    "fields": { "phone": "must be a valid TeleBirr number" }
  }
}
```

## Architecture

- `cmd/api/` — HTTP transport: `main.go` (composition root), `config.go`, `routes.go`, `middleware.go`, `policy.go`, `helpers.go`, `errors.go`, and resource handlers (`auth.go`, `dishes.go`, `orders.go`, `uploads.go`).
- `internal/delivery/` — Served Addis Ababa areas and delivery fee table in santim (free at 500.00 ETB / 50,000 santim subtotal).
- `internal/validator/` — Explicit field validator and `*validator.Error` type returning field-keyed messages.
- `internal/user/` — `User`, `Role`, redacting `Phone` type, bcrypt password hashing, and in-memory store.
- `internal/auth/` — HS256 JWT issue/verify (pinned alg, issuer, audience, expiry) and hashed single-use refresh token store.
- `internal/menu/` — `Dish`, `Filter`, `MemoryStore` behind `sync.RWMutex`, and seed data.
- `internal/order/` — `Order`, `OrderItem`, 6-state × 3-role (restaurant rejection is `pending` → `cancelled`) transition map, server-side total calculation, `MemoryStore`, and seed data.
- `internal/notify/`, `internal/jobs/`, `internal/stream/` — Email, background worker pool, WebSocket hub.
- `internal/storage/` — `Store` interface and sharded `LocalStore` using atomic temp-file-and-rename writes.
- `internal/upload/` — Magic-byte sniffing, rewind, MIME whitelist (JPEG/PNG/WebP, no SVG), dimension check (`<= 4000x4000`), and `crypto/rand` key generation.

Dependencies point inward: nothing inside `internal/` imports `net/http` or `cmd/`.

Also: `POST /v1/stream/ticket` (authed), then WebSocket `GET /v1/orders/{id}/stream?ticket=…`. Swagger UI: http://localhost:8080/swagger/index.html

## Permission Matrix

| Endpoint | Customer | Courier | Restaurant |
| --- | --- | --- | --- |
| `GET /v1/dishes` | public | public | public |
| `POST /v1/dishes` | 403 | 403 | yes (own menu) |
| `PATCH /v1/dishes/{id}` | 403 | 403 | own dish (404 else) |
| `POST /v1/dishes/{id}/image` | 403 | 403 | own dish (404 else) |
| `POST /v1/orders` | yes | 403 | 403 |
| `GET /v1/orders` | own `user_id` | assigned `courier_id` | own `restaurant_id` |
| `GET /v1/orders/{id}` | own (404 else) | assigned (404 else) | own menu (404 else) |
| `PATCH /v1/orders/{id}` | cancel pending (422 else) | on_the_way/delivered | accept/preparing/cancel pending |

Cross-user object access returns `404` rather than `403` so existence is never disclosed.

## Key Decisions

| Day | Decision | Reason |
| --- | --- | --- |
| 52 | Integer santim, never float | Binary floating point drifts on money |
| 55 | Envelope with `data`; `crypto/rand` IDs | Room for `meta` and unguessable IDs |
| 57 | `/v1` prefix, offset paging clamped to 100 | Safe contract evolution and bounded reads |
| 58 | Collect all validation errors; one error door | Frontend fixes a form in one round trip |
| 61 | HS256 JWT (15m) + hashed single-use refresh (7d) | Stateless reads with revocable renewal |
| 62 | 404 for objects, 403 for routes | Existence itself is a disclosure |
| 63 | Per-client token bucket + login 5/min limiter | Bounds brute force and traffic spikes |
| 64 | Sniff + rewind + whitelist + generated filenames | Blocks spoofed files, SVG XSS, and path traversal |
| 73 | Image upload, email notifications and live status | Day 71 asks for at least two |
| 72 | The courier is assigned when an order is accepted | The design has no assignment endpoint |
| 73 | Refuse to start without `JWT_SECRET` or `ALLOWED_ORIGINS` | A default secret means no real auth |

## Known Limitations (Deliberate)

- **In-memory stores**: All data resets on restart; a real database replaces the stores behind their interfaces in the next module.
- **Per-process rate limiter**: Limits are not shared across multiple server instances.
- **No HTTPS termination in Go**: Plain HTTP for local development; TLS terminates at a reverse proxy in production.
- **Not built**: complaint triage (Day 67), graceful shutdown (Day 68, so queued email is lost on stop) and the Postman collection (Day 69).

## Verification

```bash
make verify
```

Runs `gofmt -l .`, `go vet ./...`, `go build ./...`, `go test ./...`, `go test -race ./...`, and `./scripts/audit.sh`.
