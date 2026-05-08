# go-saas-restaurant

A curated public showcase of backend architecture patterns from Gobeto, a
production multi-tenant restaurant SaaS (private). This repo is not a complete
product — it is a focused extraction of several backend architecture patterns that are difficult to
demonstrate in a resume without code. It is readable in about 20 minutes.

The real implementation lives in a private repo. Each pattern section below
states clearly what is demonstrated here and what lives in production code only.

---

## What To Read (in order)

1. `internal/database/tenant_manager.go` — per-tenant connection pooling
2. `internal/cache/menu_cache.go` — pre-gzip snapshot cache, monotonic versioning
3. `internal/repository/cart_repository.go` — `SELECT FOR UPDATE`, TOFU PIN
4. `internal/service/order_service.go` — transaction boundary, TOCTOU prevention
5. `internal/models/order.go` — explicit finite-state machine
6. `internal/events/hub.go` — per-tenant SSE hub with monotonic invalidation signals
7. `pkg/identity/actor.go` — three-tier identity model
8. `pkg/fiscal/token_cache.go` — per-key WSAA token renewal locking
9. `tests/integration/` — benchmark (0 allocs/op) and FSM table tests
10. `tests/integration/concurrent_order_test.go` — simulation with honest label

---

## Pattern 1: Per-Tenant Database Isolation

This is the architectural shape. The real implementation is in Gobeto (private).
This showcase demonstrates the connection pooling and lazy-init pattern.

`TenantManager` resolves a tenant from an admin database and opens a dedicated
`sqlx.DB` connection pool per tenant. Tenant data lives in separate MySQL
databases, not in a shared table filtered by `tenant_id`.

```go
db, err := tm.GetTenantConnection(tenantID)
```

The pool is initialized once per tenant via `sync.Once`, evicted on idle, and
never shared across tenants. The admin DB (cobalto_admin) is used only for
tenant lookup — never for tenant data.

The repo includes demo-safe schemas in `db/admin_schema.sql` and
`db/tenant_schema.sql`. Production lifecycle work (provisioning, migrations,
billing, observability) is intentionally omitted.

---

## Pattern 2: Transactional TOCTOU Prevention

This is the core write-path correctness pattern. The real implementation is in
Gobeto. This showcase demonstrates the full transaction composition.

`OrderService.CreateTableOrder` demonstrates the write boundary:

1. Start a tenant transaction with `WithTx`
2. Lock the table row with `SELECT ... FOR UPDATE`
3. Validate table state while holding the lock (TOCTOU prevention)
4. Insert the order and items
5. Set the TOFU PIN atomically via `UPDATE ... WHERE clave IS NULL`
6. Mark the table occupied
7. Commit or rollback as one unit

The key invariant: state is checked only after the row lock is held. Checking
state before `FOR UPDATE` is the classic TOCTOU race — two goroutines could
both read `estado = "libre"` before either writes.

### Concurrency tests — honest label

`tests/integration/concurrent_order_test.go` and `tofu_pin_test.go` are
**in-memory simulations**. They use a Go mutex as a stand-in for MySQL row
locking to verify the first-writer-wins shape. Each file has a comment
explaining what a real testcontainers-based MySQL test would require.

A real contention test would use `testcontainers-go` to spin up MySQL, create
the mesas table, and run 10 goroutines all attempting `FOR UPDATE` on the same
row. Under real MySQL, the serialization is enforced by the storage engine —
not by Go.

---

## Pattern 3: Explicit FSM

The order state machine is centralized in `internal/models/order.go`:

```
iniciado -> pendiente -> en_cocina -> listo -> entregado -> pago
```

`iniciado -> en_cocina` is a legal shortcut (fast-path for counter orders).
`cancelado` is reachable from non-terminal states. Terminal states have no
outgoing transitions. Invalid transitions return a typed error; callers do not
need to know the valid set.

---

## Pattern 4: Snapshot Cache Hot Path

This is the implemented and benchmarked pattern. Run `make bench` or:

```bash
go test -bench=BenchmarkMenuCacheHotPath -benchmem ./tests/integration/...
```

Expected output: `0 allocs/op`. Menu reads return a pre-built pointer — no
JSON marshaling, no gzip compression, no DB call on hit.

`SetCache` builds the JSON and gzip bytes once at write time, copies all inputs
before publishing (so caller mutations cannot affect cached state), and assigns
a monotonically increasing `Version` via `atomic.AddInt64`.

`MergeCache` is a field-level replacement merge: a non-nil field in the new
entry replaces that field; nil means "keep existing." It does not append
individual products.

---

## Pattern 5: SSE Cache Invalidation with Monotonic Versioning

This pattern demonstrates the SSE cache invalidation and monotonic versioning flow used in Gobeto.

The real SSE delivery (HTTP handler holding response writer open) is in Gobeto.
`internal/events/hub.go` demonstrates the architectural shape extracted from Gobeto:

- `Hub` groups subscribers per tenant: `map[int]map[*subscriber]struct{}`
- `Subscribe(tenantID)` returns `(<-chan Event, func())` — the cleanup closure
  is deferred in the HTTP handler and removes the subscriber on disconnect
- `BroadcastMenuUpdate(tenantID, version)` is the domain method called after
  every menu write; it early-returns if no clients are connected
- Slow or disconnected subscribers drop events (non-blocking `select`) rather
  than stalling the writer
- A background heartbeat goroutine pings all tenants every 30s; exits on `stopCh`
- The pattern: after `MergeCache`, the service calls `hub.BroadcastMenuUpdate`
  and each connected SSE handler reads its channel and writes `data: ...`

The monotonic `Version` field in `MenuCacheEntry` (see `menu_cache.go`) is the
source of truth for ordering. Clients compare their cached version to the
broadcast version and re-fetch only when stale.

---

## Pattern 6: Three-Tier Identity

This pattern demonstrates the normalized identity model used across authenticated users, dine-in guests, and anonymous off-premises orders.

The real middleware chain and JWT/token validation is in Gobeto.
`pkg/identity/actor.go` demonstrates the normalized identity model used by the
production middleware chain, with inline documentation explaining why three tiers
exist and when each applies.

---

## Pattern 7: WSAA Token Rotation (ARCA / Argentina Tax Authority)

CV claim: "per-punto_venta serialized locks preventing duplicate invoice
numbers... automated WSAA token rotation."

The real PKCS7/CMS XML signing, ARCA HTTP calls, and invoice emission are in
Gobeto. `pkg/fiscal/token_cache.go` demonstrates the per-key locking pattern:

- Each (tenantID, serviceID) pair gets its own `*sync.Mutex` for renewal
- Concurrent requests for different tenants renew in parallel
- Two concurrent requests for the same (tenant, service) serialize: the second
  waits, then finds a valid token in `Get` without making an HTTP call

This is the pattern that prevents two goroutines from both detecting a stale
token and both making a WSAA renewal call — which would result in two tokens
where one is immediately invalidated, and a window where invoice calls fail.

---

## Commands

```bash
go test ./...
go test -race ./tests/integration/...
go test -bench=BenchmarkMenuCacheHotPath -benchmem ./tests/integration/...
```

---

## What Is Intentionally Not Here

| Concern | Reason omitted |
|---|---|
| Auth middleware, JWT validation | Product complexity, not an architectural pattern |
| MercadoPago OAuth + webhooks | Requires real credentials and webhook infrastructure |
| ARCA HTTP calls, PKCS7 signing | Requires AFIP test certificates and legal context |
| Full SSE HTTP handler | Requires running server + client; hub shape shown in internal/events |
| Invoice PDF generation + R2 storage | Infrastructure-dependent, not a pattern |
| Tenant provisioning + migrations | Operational lifecycle, not correctness patterns |
| Real MySQL contention test | Requires testcontainers; noted in each simulation file |
| Complete menu/order product surface | This repo is about patterns, not product coverage |

The private Gobeto repo contains all of the above.
