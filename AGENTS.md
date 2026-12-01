# sodax-scan

Explorer for SODAX cross-chain messages and intents. Public site: https://sodaxscan.com (testnet: https://testnet.sodaxscan.com).

## Layout

| Path | What | Stack |
|---|---|---|
| `server/` | Public explorer pages + JSON API at `/api`, one binary | Go stdlib + pgx, `html/template`, hand-written CSS (`static/app.css`, no build step), one hand-written JS file |
| `indexer/` | Pollers that read chains/relayer and write the `messages` table | TypeScript on Bun |
| `tools/deploy/deploy` | Server-side pick list: git pull + `docker compose up -d --build` | bash |
| `tools/addchain/` | Wizard that registers a new chain across the repo (`make add-chain`) | Go |
| `api/`, `explorer/` | Legacy Express API and Next.js explorer, being replaced by `server/` (ticket #173). Do not add features here. | Node |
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
deploy all        # or: indexer | scan | status | logs [service]
```

`SODAX_COMPOSE_FILE` picks the compose file (default `docker-compose-mainnet.yml`).

## Database safety

- `localhost:5432` in local `.env` files is usually an SSH tunnel to the **live production DB**. Any script that writes runs against prod. Read-only queries only unless explicitly asked.
- `server/` reads `PG*` env vars. The indexer and its scripts read `DB_*`; using `PG*` there fails with a SCRAM error.

## Domain notes

- A row in `messages` is one event, not one intent. Relayer rows have `sn`; hub-only rows have `sn IS NULL`. Both kinds share `intent_tx_hash`.
- Route kinds (relay, mpc, hub, solver) are defined once in `server/store.go` `kindConditions`.
- Hub-origin rows are always `executed` or `rollbacked`, never `pending`; relayer rows can be `pending`.
- "Total Messages" counts rows (events). Do not dedupe one side only.
- If one chain's messages stick at `SendMsg`, check that chain's RPC head age first; a stale RPC is the usual cause.
- Hub poller cursor lives in `indexer/.cursors/sonic_hub_intents.json` and is bind-mounted; the file overrides env.

## Adding a chain

Follow `docs/add-new-network.md` or run `make add-chain`. Both still target the legacy `api/` and `explorer/` files; until they are updated, also add the chain to `server/configs/*_deployment.json`, `server/config.go` (`explorerTxURLs`), `server/networks.go` and a logo in `server/static/images/network-<key>.png`.

## Conventions

- Code comments: none by default, one short line at most when a name cannot carry the intent.
- No em dashes in code, docs, commits or UI copy you write.
- Branch off `master`; PRs reference the board ticket.
