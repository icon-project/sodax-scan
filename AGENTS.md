# sodax-scan

Explorer for SODAX cross-chain messages and intents. Public site: https://sodaxscan.com (testnet: https://testnet.sodaxscan.com).

## Layout

| Path | What | Stack |
|---|---|---|
| `server/` | Public explorer pages + JSON API at `/api`, one binary | Go stdlib + pgx, `html/template`, hand-written CSS (`static/app.css`, no build step), one hand-written JS file |
| `indexer/` | Pollers that read chains/relayer and write the `messages` table | TypeScript on Bun |
| `tools/deploy/deploy` | Server-side pick list: git pull + `docker compose up -d --build` | bash |
| `docs/` | `add-new-network.md`, API notes, design system | |

```mermaid
flowchart TD
  C[Chains + relayer] --> I[indexer]
  I -->|writes| DB[(Postgres: messages)]
  DB -->|reads| S[server: pages + /api]
  S --> U[Browser]
```

## Principles

- Keep the public path dependency-free: no npm, no third-party JS, no CSS build step. New Go deps need a real reason.
- Pages must work with JavaScript disabled (filters, pagination and search are plain GET links and forms).
- The CSP forbids inline styles and scripts; a test fails on any `style=` attribute.
- `/api` response shapes are a public contract. Do not rename or drop fields.

## Commands

```sh
# server
cd server && go vet ./... && go test ./... && go build
PORT=4000 USE_MAINNET=true PGHOST=... go run .   # needs PG* env, see server/.env.example

# indexer
cd indexer && bun test && bun run lint

# deploy (on the host)
deploy            # interactive menu
deploy all        # or: indexer | scan | smoke | traffic [since] | status | logs [service]
```

`SODAX_COMPOSE_FILE` picks the compose file (default `docker-compose-mainnet.yml`).

## Database safety

- `localhost:5432` in local `.env` files is usually an SSH tunnel to the **live production DB**. Any script that writes runs against prod. Read-only queries only unless explicitly asked.
- `server/` reads `PG*` env vars. The indexer and its scripts read `DB_*`; using `PG*` there fails with a SCRAM error.

## Database load

The `messages` table lives on the shared relayer RDS instance (`v3-mainnet-relayer-db`, small burstable class). On 2026-12-01 the server pushed it to ~78% CPU and drained its CPU credits within an hour of going live. Two settings in `server/store.go` fixed it and are locked by `server/db_guard_test.go`:

- `dbQueryExecMode = pgx.QueryExecModeExec`: plans every query with its real parameters. pgx's default statement cache lets Postgres switch the list and count queries to generic plans that scan the whole table on every 2s poll.
- `dbMaxConns = 4`: caps how much parallel load the server can put on the DB.

Do not change either value, and do not edit the guard test to make it pass. If the server genuinely needs more DB capacity, upgrade the RDS instance first, then change the values in the same PR with the owner's sign-off. After any change to server queries or polling, watch RDS CPU and DBLoad for a few minutes after deploy.

Further protection, in order of what a request hits:

- nginx 403s known AI crawlers and a scraper with fake Edge 120-122 user agents (`$blocked_agent`), and rate limits per IP.
- nginx caches public pages (`proxy_cache pages`, 10 MB keys, 200 MB disk max). The server opts a page in with `X-Accel-Expires` via `Web.shared`; admin requests (`sodax_debug` cookie) are never cached. When the server is busy or erroring, nginx serves the stale copy.
- List pages stop at `maxListRows` (10,000 rows); deeper browsing goes through search or `/api`.
- Filter menus are GET forms, never links: a residential-proxy crawler followed filter links into endless network combinations (2026-12-10). `Web.filtersFrom` 404s unknown networks, actions, statuses and more than 5 values per filter before any query runs, and nginx 403s filtered pages without a `Sec-Fetch-Site` header (every modern browser sends one) and caps the rest at 1/s sitewide via `filter_rl`, except navigations from our own pages (`Sec-Fetch-Site: same-origin`), so a bot replaying URLs cannot starve real users. That bot also fakes `Sec-Fetch-Site`, so filtered pages need a signed `t` token (`server/filtertoken.go`, valid 24 h, carried by every filter form and pager link). Without a valid token the page shows the filters and a "Show results" button and runs no list query. The token is global, not per IP, because nginx shares cached pages across visitors.
- `server/gate.go` allows at most `dbMaxConns` queries at once, allows only one heavy query (filters, deep pages, search) at a time so a 2 vCPU instance keeps headroom, and returns 503 after 500 ms of waiting. Every query has a 5 s `statement_timeout`.

See `docs/monitoring.md` for alarms and `deploy traffic`.

## Domain notes

- A row in `messages` is one event, not one intent. Relayer rows have `sn`; hub-only rows have `sn IS NULL`. Both kinds share `intent_tx_hash`.
- Route kinds (relay, mpc, hub, solver) are defined once in `server/store.go` `kindConditions`.
- Hub-origin rows are always `executed` or `rollbacked`, never `pending`; relayer rows can be `pending`.
- "Total Messages" counts rows (events). Do not dedupe one side only.
- If one chain's messages stick at `SendMsg`, check that chain's RPC head age first; a stale RPC is the usual cause.
- Hub poller cursor lives in `indexer/.cursors/sonic_hub_intents.json` and is bind-mounted; the file overrides env.

## Adding a chain

Follow `docs/add-new-network.md`.

## Conventions

- Code comments: none by default, one short line at most when a name cannot carry the intent.
- No em dashes in code, docs, commits or UI copy you write.
- Branch off `master`; PRs reference the board ticket.
