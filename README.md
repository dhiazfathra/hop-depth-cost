# hop-depth-cost

**What does the SHAPE of a call graph cost, holding total work constant?**

One read endpoint — a user composed with its orders — served seven ways against the same
Postgres, with the same SQL, the same pool settings and **byte-identical JSON to the client**.
Every arm reads exactly the same rows and returns exactly the same bytes; the only thing that
varies is the shape of the call graph in front of that read. So the measured delta is depth and
width and nothing else.

The point is to decompose the p99 into its two structural terms: a serial chain pays the **sum**
of its hops, a fanout pays the **slowest of N** branches.

| arm        | shape                                                                        | depth | width |
| ---------- | ---------------------------------------------------------------------------- | ----- | ----- |
| `monolith` | one process, one SQL join, one JSON encode — no network hop                  | 0     | 1     |
| `serial1`  | gateway → 1 service, which reads all rows                                    | 1     | 1     |
| `serial3`  | gateway → 3 chained services, each forwarding the payload along              | 3     | 1     |
| `serial5`  | gateway → 5 chained services, each forwarding the payload along              | 5     | 1     |
| `fanout3`  | gateway → 3 services **concurrently**, each returning 1/3 of the rows        | 1     | 3     |
| `fanout5`  | gateway → 5 services **concurrently**, each returning 1/5 of the rows        | 1     | 5     |
| `bff`      | gateway → 3 services concurrently, each calling one more downstream serially | 2     | 3     |

Every arm except `monolith` is swept over both transports — HTTP/1.1 + JSON and gRPC/HTTP2 +
protobuf — and all arms over three composed-response sizes, verified on the wire:

| size   | orders in response | JSON bytes to client |
| ------ | ------------------ | -------------------- |
| small  | 4                  | 1 279                |
| medium | 200                | 54 251               |
| large  | 4 000              | 1 086 194            |

`monolith` has no transport dimension: there is no hop to choose a transport for.

## How total work is held constant

A width-`W` fanout does not read `W` copies of the data. `internal/store.Slice` tiles the
`LIMIT` rows into `W` non-overlapping `(offset, limit)` ranges of the _same_ `ORDER BY o.id`
row set, and `store.Merge` concatenates the branch results in branch order — which reproduces
the monolith's ordering exactly. So the `W` branches together read precisely the rows the
monolith reads alone, and the client bytes are identical.

Two things this deliberately does not equalise, both stated rather than hidden:

- Each branch's `JOIN` re-reads the single `users` row, so a width-`W` fanout does `W`
  primary-key lookups of one row instead of 1. Against `W` slices of up to 4 000 order rows
  that is noise, but it is not zero.
- A serial chain's intermediate hops decode and re-encode the full payload. That _is_ the cost
  being measured, not a confound.

`scripts/run.sh` asserts the identity before it measures anything: `bench/parity_test.go` fails
the whole run if any arm returns content differing from the monolith's for the same key set.
`results/summary.md` independently flags any arm whose response bytes drift more than 2% from
the monolith's, computed from k6's `data_received / http_reqs`.

## Method

- **Open loop only.** k6's `constant-arrival-rate` executor, never a closed-loop VU count, so a
  slower shape shows up as latency instead of as a quietly reduced offered load.
- **Arrival rates** were calibrated with short probe runs to a rate every arm sustains with zero
  dropped iterations and no queue growth, then held there for all of them: **small 1 500/s,
  medium 300/s, large 20/s**.
- **Run length is set by sample count, not by the clock.** A p99 is only as good as the number of
  observations in its top percentile, so each payload class runs long enough to put a useful
  number there: small 20 s (~30 000 requests), medium 30 s (~9 000), large 90 s (~1 800). The
  large payload at 20/s for 20 s puts just 4 samples in the top percentile, which makes the p99 a
  coin flip on whether one transient stall lands inside the window — measured, and discarded.
- **VU ceilings are capped per payload class**: 64/256 small, 32/128 medium, 16/64 large. An
  open-loop executor allocates a virtual user per in-flight request, so an uncapped ceiling lets
  one stall cascade into hundreds of concurrent multi-megabyte requests — enough to take a fanout
  gateway down and turn the cell into a row of zeroes.
- **A dead node can never become a data point.** `scripts/run.sh` health-checks every gateway
  before each cell and refuses to record a cell in which more than 1% of requests failed.
- **4 reps per cell**, rep 1 discarded as warm-up. The summary reports the spread of p99 across
  the kept reps and flags any cell whose reps disagree by more than 20%.
- **Fixed seed** (`20260824`), so the planted dataset is identical on every run.
- **Per-topology transport floor.** An empty request through the _identical_ call graph, for
  every serial depth and every fanout width, over both transports. The floors are what the
  serial-sum and slowest-of-N predictions are built from, so the decomposition rests on measured
  per-hop cost rather than an assumed one.
- **One variable per comparison.** The summary reports shape at a fixed transport and transport
  at a fixed shape in separate tables; the two are never folded into one row.

## Pinned image digests

Everything is pinned by digest, not by tag:

| image                | digest                                                                    |
| -------------------- | ------------------------------------------------------------------------- |
| `postgres:18-alpine` | `sha256:d3e1620b530c944afa6e887d22eb899824da68e19c52024bf98f5220c88a65b2` |
| `grafana/k6`         | `sha256:5221b620a4f874faff6e32ba597aa667c058391fe4898b1c6f6377f062c6cdec` |
| `golang:1.27-alpine` | `sha256:4c9fe60190a2a3350ddc51de80d0224b8a6698d12bdfc999fee45ea9d6c46dbc` |
| `alpine:3.21`        | `sha256:48b0309ca019d89d40f670aa1bc06e426dc0931948452e8491e3d65087abc07d` |

k6 runs from the pinned image _inside_ the compose network rather than on the host, so the
measurement path does not include the host-to-VM port-forwarding proxy — which on macOS is
noisier than the hop being measured.

## Headline

See `results/summary.md`, regenerated by every run.

## Machine

Apple M1 Pro, 8 cores, 16 GB RAM, macOS (Darwin 25.6.0). Docker via OrbStack 29.4.0. Go 1.27,
k6 from the pinned `grafana/k6` image.

## Reproduce cold

```bash
git clone https://github.com/dhiazfathra/hop-depth-cost && cd hop-depth-cost
make bench
```

`make bench` builds the image, brings the stack up, seeds the fixed-seed dataset, asserts every
arm against planted truth, measures the per-topology floors and the whole shape matrix inside a
single exclusive benchmark-lock window, writes `results/summary.md`, and brings the stack down
with `docker compose down -v`.

Re-run it to resume: any cell whose result file already exists is skipped, so a single failed
cell can be deleted and re-measured on its own. To target a subset without touching the rest:

```bash
ARMS="serial5 bff" PAYLOADS=large ./scripts/run.sh
```

Individual pieces:

```bash
make test    # go test ./...  (the parity test skips when the stack is down)
make lint    # golangci-lint run
make clean   # docker compose down -v
go test ./bench -run '^$' -bench . -benchtime 200x -v   # serialization + loopback RTT floor
```

## Layout

- `cmd/app` — every arm behind a `MODE` switch, so all arms share one binary and one encoder.
  `monolith`, `svc` (a chain/fanout node), `gw-serial`, `gw-fanout`, `gw-bff`.
- `cmd/seed` — fixed-seed dataset generator (50 users × 4 000 orders, no unseeded randomness).
- `internal/store` — the single SQL statement, the pool settings, and `Slice`/`Merge`.
- `proto/read.proto` + `internal/pb` — the gRPC contract. `ReadRequest` carries `offset` and
  `hops`, which is what lets one node type serve every depth and every width.
- `load/read.js` — the k6 harness. `scripts/run.sh` — the one command.

## Topology and env vars

A service node forwards when `hops > 1` and reads its slice when `hops == 1`, so one chain of
five nodes serves depth 1, 3 and 5, and the same five nodes serve the width-3 and width-5
fanouts. `bff` gets three independent depth-2 legs so no node does double duty as both a branch
and another branch's leaf.

| env var          | on       | meaning                                     |
| ---------------- | -------- | ------------------------------------------- |
| `MODE`           | all      | which arm this process is                   |
| `DATABASE_URL`   | all      | Postgres DSN                                |
| `POOL_MAX_CONNS` | all      | pgx pool size, fixed at 16 across every arm |
| `LISTEN`         | all      | HTTP listen address                         |
| `GRPC_LISTEN`    | `svc`    | gRPC listen address                         |
| `NEXT_HOP`       | `svc`    | next node in the chain, over HTTP           |
| `NEXT_HOP_GRPC`  | `svc`    | next node in the chain, over gRPC           |
| `TARGETS`        | gateways | comma-separated branch base URLs            |
| `TARGETS_GRPC`   | gateways | comma-separated branch gRPC addresses       |
| `DEPTH`          | gateways | default serial depth per branch             |
| `WIDTH`          | gateways | default fanout degree                       |
| `PPROF_ADDR`     | all      | pprof listen address, debug only            |

## License

MIT — Copyright (c) 2026 Dhiaz Fathra
