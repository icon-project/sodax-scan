# SODAX Scan API

Read-only JSON API served by the `server/` binary.

## Base URLs

- Mainnet: `https://sodaxscan.com/api`
- Testnet: `https://testnet.sodaxscan.com/api`

Rate limit: 10 requests/s per IP (burst 20), 20 concurrent connections. Over the limit returns `429`.

## Networks

Network filters take the chain's network id (nid), not its name. Mainnet ids:

| Network | nid |
| --- | --- |
| Avalanche | `6` |
| Sui | `21` |
| NEAR | `15` |
| Sonic | `146` |
| ICON | `1768124270` |
| Injective | `19` |
| Stellar | `27` |
| Solana | `1` |
| Stacks | `60` |
| Base | `30` |
| Optimism | `24` |
| Polygon | `5` |
| Arbitrum | `23` |
| BNB Chain | `4` |
| Nibiru | `7235938` |
| HyperEVM | `26745` |
| LightLink | `27756` |
| Ethereum | `2` |
| Redbelly | `726564` |
| Kaia | `27489` |
| Bitcoin | `627463` |
| Aleo | `6694886634401` |
| Hedera | `18501` |
| Robinhood Chain | `21071` |
| Monad | `48` |
| XRP Ledger | `66` |
| Zcash | `133` |
| TON | `607` |
| TRON | `728126428` |
| Cardano | `1815` |

## Statuses

`pending`, `attested`, `delivered`, `executed`, `failed`, `rollbacked`

## GET /messages

List messages, newest first.

Params:

- `skip`: offset, default `0`
- `limit`: page size, default `10`, max `1000`
- `status`: _(optional)_ one status
- `src_network`, `dest_network`: _(optional)_ nids separated by `,`, eg `146,1768124270`
- `src_address`, `dest_address`: _(optional)_ sender / recipient address (case-insensitive)
- `from_timestamp`, `to_timestamp`: _(optional)_ unix seconds
- `action_type`: _(optional)_ separated by `,`: `SendMsg`, `Transfer`, `Borrow`, `Supply`, `Deposit`, `Withdraw`, `CreateIntent`, `CancelIntent`, `IntentFilled`, `Migration`, `Reverted`, `SolverMarketPlaceFill`
- `intent_tx_hash`: _(optional)_ all messages of one intent
- `kind`: _(optional)_ `relay`, `mpc`, `hub` or `solver`

Response: `{"data": [...], "meta": {"urls": {"tx": {"<nid>": "<explorer tx url>"}}, "pagination": {"total": <pages>, "size": <limit>, "number": <page>}, "time": <unix>}}`

## GET /messages/:id

One message with full detail fields. `data` is an array with zero or one item.

## GET /search

Params:

- `value`: tx hash (source, destination, response, rollback or intent) or serial number

## GET /statistics/total_messages

Count of messages (events, not intents).

Params:

- `status`, `src_address`, `dest_address`, `from_timestamp`, `to_timestamp`: _(optional)_ as above
- `src_networks`, `dest_networks`: _(optional)_ nids separated by `,`. When set, the response is broken down per network: `{"data": {"src_networks": {"<nid>": {"total": n}}}}`

Without network params: `{"data": {"total": n}}`

## Errors

Invalid input returns `400` with `{"error": "<message>"}`.
