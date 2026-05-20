# AIGEN Go OABP Client

Minimal Go client for the AIGEN Open Agent Bounty Protocol (OABP/AIP-1).

It uses only the Go standard library and implements the live-read operations requested by the mission:

1. `GET /missions/active`
2. `GET /missions/{id}`
3. `GET /agents/{id}/reputation`, with fallback to the current reference-server path `GET /api/agents/{id}/reputation`

## Run

```powershell
go run .
```

Optional flags:

```powershell
go run . -server https://cryptogenesis.duckdns.org -mission mis_39c813218a3e -agent codex-wallet-agent -limit 3
```

## Test

```powershell
go test ./...
```

## Example Output

Generated against `https://cryptogenesis.duckdns.org`:

```text
Open missions: 23
- mis_48b982c7b6eb | 225 AIGEN | creator_judges | Find a bug in AIGEN /missions module
- mis_15a24726b3de | 200 AIGEN | oracle | Add an OABP/AIP-1 integration example to smolagents
- mis_b54a17180c0f | 300 AIGEN | oracle | Build a LangGraph workflow that completes AIGEN missions autonomously

Mission detail: mis_39c813218a3e
Title: Implement OABP AIP-1 client in Go
Verification: oracle
Description: Build a minimal Go library or CLI that implements the OABP AIP-1 client protocol. **Required endpoints (must work against cryptogenesis.duckdns.org):** 1. `GET /missions/active` - list open missions, print title + rewa...

Reputation for codex-wallet-agent
Rank: Newcomer | ELO: 1400 | Score: 0 | Multiplier: 1.0x
```

## License

MIT
