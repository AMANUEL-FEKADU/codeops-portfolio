# Addis Eats API — Capstone Design

## 1. Scope

Addis Eats is a food-delivery API for Addis Ababa serving three roles: customers, couriers, and restaurants.

**In scope (Must):** dish catalogue (list, fetch, create, edit), ordering with server-computed santim totals, order lifecycle transitions, JWT authentication with refresh rotation, role and ownership authorisation, security defences (rate limiting, CORS whitelist, body caps, strict PATCH structs, security headers), and dish image upload (the Day 73 chosen advanced feature).

**Out of scope (Will not):**
- **Payment capture (TeleBirr):** totals are computed carefully in integer santim, never charged.
- **Real database (PostgreSQL):** in-memory stores sit behind interfaces ready to be swapped in the next module.
- **Multi-instance rate limiting:** the limiter lives in process memory.
- **AI complaint triage, SMTP notifications, WebSocket streaming, Swagger generation, and worker pools:** omitted to keep strictly to the taught Days 51–58, 61–64, and 70–73 capstone scope (Day 73 selects one advanced feature: dish image upload).

## 2. Order Transition Table

Six states × three roles = 108 combinations. Deny by default: only these 6 transitions return `true`.

| From | To | Role |
| --- | --- | --- |
| `pending` | `cancelled` | `customer` |
| `pending` | `accepted` | `restaurant` |
| `pending` | `rejected` | `restaurant` |
| `accepted` | `preparing` | `restaurant` |
| `preparing` | `on_the_way` | `courier` |
| `on_the_way` | `delivered` | `courier` |

Any other move returns `422 Unprocessable Entity` with `error.fields.status` naming both states (e.g. `"cannot move from delivered to cancelled"`).

## 3. Data Model & Invariants

| Must always be true | Enforced by | Violation |
| --- | --- | --- |
| An order has at least one item | Validator | `422` (`fields.items`) |
| `total = subtotal + delivery + service` | Domain constructor | Impossible — computed |
| Money is a non-negative integer in santim | Type + validator | `422` or compile error |
| Status change follows transition table | Domain (`CanTransition`) | `422` (`fields.status`) |
| Only the owner/assigned role reads an order | Policy layer | `404`, indistinguishable |
| Phone is a valid Ethiopian mobile (`09`/`07` + 8 digits) | Validator after normalising | `422` (`fields.phone`) |
| Image key belongs to one dish; old file deleted | Upload handler | Old key deleted after update |

## 4. Two Key Write Endpoints

### `POST /v1/orders`
- Auth: `customer` role required.
- Request: `{ "area": "Bole", "items": [{ "dish_id": "d-1", "quantity": 2 }] }`
- Notes: `user_id` comes from the JWT `sub` claim. Unit prices are copied from the menu store. `service_santim` is 5% of subtotal truncated via integer division (`subtotal * 5 / 100`).
- Success: `201 Created` + `Location: /v1/orders/{id}` + `{ "data": order }`.
- Failures: `400` bad JSON / unknown field / body > 1 MB, `401` missing/bad token, `403` wrong role, `422` validation or unknown `dish_id`, `429` rate limited, `500` unexpected error.

### `PATCH /v1/orders/{id}`
- Auth: any authenticated role (`authed`).
- Request: `{ "status": "cancelled" }` (no `total_santim` or `user_id` field exists on the struct).
- Order of checks: existence (`404`) → ownership (`404`) → legality (`422` naming both states).
- Success: `200 OK` + `{ "data": order }`.

## 5. Layers

| Layer | Lives in | Knows about |
| --- | --- | --- |
| Transport | `cmd/api` | HTTP, JSON, status codes. No business rules. |
| Policy | `cmd/api/policy.go` | Claims and domain objects. |
| Domain | `internal/menu`, `internal/order`, `internal/user`, `internal/delivery` | Rules only. Zero `net/http`. |
| Store | `Store` interfaces + `MemoryStore` | Persistence returning copies and domain errors. |
| Services | `internal/auth`, `internal/storage`, `internal/upload`, `internal/validator` | Tokens, files, image checks, validation. |

## 6. Request Trace: `PATCH /v1/orders/{id}`

1. `recoverPanic`, `secureHeaders`, `enableCORS`
2. `rateLimit` → `429` if exhausted
3. `requireAuth` → `401` if missing/invalid token
4. Decode strict request struct (`DisallowUnknownFields`, 1 MB cap) → `400`
5. `orders.ByID` → `404` if missing
6. `policy.canModify` → `404` if not yours
7. `order.CanTransition` → `422` if illegal move
8. `orders.SetStatus` → `500` if store fails
9. `writeJSON(200, envelope{"data": order})`
