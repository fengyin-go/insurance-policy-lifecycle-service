# Insurance Policy System

A pure Go (stdlib only) RESTful backend for insurance policy management.

## Quick Start

```bash
# Build
go build -o server ./cmd/server

# Run
./server
# Or with custom config:
PORT=8080 AUTH_TOKEN=your-token ./server
```

Server listens on `:8080` by default.

## Architecture

- `cmd/server/main.go` — entry point
- `internal/app/app.go` — dependency wiring
- `internal/config/config.go` — env-based config
- `internal/model/` — domain entities + validation + state machines
- `internal/store/` — in-memory store interfaces & implementations
- `internal/service/` — business logic
- `internal/handler/` — HTTP handlers (Go 1.22 ServeMux method routing)
- `pkg/httpx/`, `pkg/idgen/`, `pkg/logger/` — shared utilities

## Auth & Middleware

All API endpoints require header:
```
Authorization: Bearer insurance-test-token
```

Built-in middleware:
- Request logging
- Panic recovery
- Bearer token auth (401 on missing/invalid)
- Token-bucket rate limiting (429 when exceeded)

## API Reference

### Products
| Method | Path | Description |
|--------|------|-------------|
| POST | /api/products | Create product |
| GET | /api/products | List products (page, category, status, keyword, min_premium, max_premium) |
| GET | /api/products/{id} | Get product by ID |
| PUT | /api/products/{id} | Update product |
| DELETE | /api/products/{id} | Delete product |

### Customers
| Method | Path | Description |
|--------|------|-------------|
| POST | /api/customers | Create customer |
| GET | /api/customers | List customers (page, keyword, gender, phone) |
| GET | /api/customers/{id} | Get customer by ID |
| PUT | /api/customers/{id} | Update customer |
| DELETE | /api/customers/{id} | Delete customer |

### Agents
| Method | Path | Description |
|--------|------|-------------|
| POST | /api/agents | Create agent |
| GET | /api/agents | List agents (page, keyword, status, level) |
| GET | /api/agents/{id} | Get agent by ID |
| PUT | /api/agents/{id} | Update agent |
| DELETE | /api/agents/{id} | Delete agent |

### Policies
| Method | Path | Description |
|--------|------|-------------|
| POST | /api/policies | Create policy (cross-validates product/customer/agent) |
| GET | /api/policies | List policies (page, status, product_id, customer_id, agent_id, keyword, start_date_gte, start_date_lte) |
| GET | /api/policies/{id} | Get policy by ID |
| PUT | /api/policies/{id} | Update policy |
| PATCH | /api/policies/{id}/status | Update policy status (state machine) |
| DELETE | /api/policies/{id} | Delete policy |

### Payments
| Method | Path | Description |
|--------|------|-------------|
| POST | /api/payments | Create payment (success activates policy when total paid >= premium) |
| GET | /api/payments | List payments (page, policy_id, status, method, pay_date_gte, pay_date_lte) |
| GET | /api/payments/{id} | Get payment by ID |
| PUT | /api/payments/{id} | Update payment |
| DELETE | /api/payments/{id} | Delete payment |

### Claims
| Method | Path | Description |
|--------|------|-------------|
| POST | /api/claims | Create claim (requires active policy; amount <= coverage) |
| GET | /api/claims | List claims (page, status, policy_id, customer_id, keyword, amount_gte, amount_lte) |
| GET | /api/claims/{id} | Get claim by ID |
| PATCH | /api/claims/{id}/status | Update claim status (state machine) |
| DELETE | /api/claims/{id} | Delete claim |

### Commissions
| Method | Path | Description |
|--------|------|-------------|
| POST | /api/commissions | Create commission |
| GET | /api/commissions | List commissions (page, agent_id, policy_id, status) |
| GET | /api/commissions/{id} | Get commission by ID |
| POST | /api/commissions/{id}/settle | Settle commission |
| POST | /api/commissions/{id}/cancel | Cancel commission |
| DELETE | /api/commissions/{id} | Delete commission |

### Statistics
| Method | Path | Description |
|--------|------|-------------|
| GET | /api/stats/overview | Global overview (policy/claim/commission counts & totals) |
| GET | /api/stats/by-category | Stats grouped by product category |
| GET | /api/stats/by-agent | Stats grouped by agent |
| GET | /api/stats/by-policy-status | Stats grouped by policy status |
| GET | /api/stats/customer-rank | Customer ranking by policy count & premium |
| GET | /api/stats/export | JSON export snapshot |

## Domain Rules

- Policy state machine: `pending → active / surrendered`; `active → lapsed / expired / surrendered`
- Claim state machine: `submitted → reviewing → approved / rejected`; `approved → settled`
- Payment success triggers policy activation when cumulative paid amount >= premium
- Claim amount cannot exceed product coverage; only active policies can claim
- Commission is calculated by `agent.commission_rate` (per-mille) against policy premium
- Amounts are stored in **cents** (int64)

## Testing

```bash
go test ./...
```

Tests cover:
- Store CRUD + conflict + not-found
- Service business logic: state machines, payment activation, claim limits, commission calc
- Handler integration: auth, rate limit, CRUD, filters, validation, 404/400/409/401/429

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| PORT | 8080 | HTTP server port |
| ADDR | :PORT | Listen address |
| MAX_PAGE_SIZE | 100 | Max items per page |
| AUTH_TOKEN | insurance-test-token | Bearer token for API access |
| LOG_LEVEL | info | Log level (debug/info/warn/error) |
