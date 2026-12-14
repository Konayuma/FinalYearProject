# White Cell

A local mobile-money defence simulator for synthetic data only. The Go gateway owns SQLite. The React dashboard, Go simulator and mock login and wallet interfaces use HTTP on loopback.

[Product requirements](PRD.md) · [Tracker](TRACKER.md) · [SRS](SRS.md) · [Verification record](docs/evidence/acceptance.md)

## Start the demo

Bundles are built for Linux x86-64, Windows x86-64 and macOS (Intel and Apple Silicon). From the project root or an extracted bundle, run the following command. Keep the server in this directory so it can find its policy and dashboard.

```sh
./bin/controlplane
```

On Windows, extract the zip, open PowerShell in the `white-cell` folder and run `.\bin\controlplane.exe`. Use the same `.\bin\name.exe` form wherever this page shows `./bin/name`. Windows may ask whether to allow network access. The server only listens on 127.0.0.1, so you can decline. On macOS, a downloaded bundle is quarantined because it is unsigned. Clear that once with `xattr -dr com.apple.quarantine .` from the extracted folder.

1. Open http://127.0.0.1:8080. On a fresh dashboard, try **Allowed**, **Flagged** and **Blocked** to explore the default policy without creating records. With existing data, open **Guide** for the same walkthrough.
2. Select **Run demo**. Enter your local analyst token and select **Unlock** to add 13 synthetic events. **Where do I find my token?** explains how to use the private file at `data/analyst.token` or your configured `WHITE_CELL_TOKEN` (at least 16 characters). To copy it without displaying it, run one of these in another terminal from the project folder and paste directly into the dialog: `wl-copy --paste-once < data/analyst.token` on Linux with Wayland, `pbcopy < data/analyst.token` on macOS, or `Get-Content data\analyst.token | Set-Clipboard` in PowerShell on Windows. Never share the token. On Linux and macOS the file is readable only by your account. On Windows it inherits the permissions of the folder it is in, so keep the bundle inside your user profile, not a shared folder. **Lock** or reload to forget it.
3. The dashboard selects the new run. Expect 9 allowed, 2 flagged, 2 blocked and 2 open incidents under the default policy. **Review flagged login** opens the 50-point incident. Inspect R1 and R2, select **Mark reviewed**, then **Close incident**. **Inspect blocked transfer** opens the 70-point transfer with R4–R6 and both verification results.
4. Use **View identity history** to see the audit trail across all runs. Filter by record type and UTC range. Return to **Events** to export the selected event’s run metrics. The **Showing** menu switches runs. Reloading restores **All runs**. To start an independent session, stop the server with Ctrl+C and use a new `-db data/session2.sqlite` filename or `-db :memory:` for a disposable session.
5. To demonstrate escalation separately, run `./bin/controlplane -port 8081 -db :memory: -probe-fault control`. Visit http://127.0.0.1:8081 and run the demo. Two high-priority incidents join the two normal flags. The alternative fault is `target`. Faults require in-memory storage.

The default database is `data/whitecell.sqlite`. Run a single gateway per database. On a 503 check local logs before retrying. Restart after restoring storage to import the adjacent `.recovery` diagnostics and reconcile committed blocks missing action records. A failed request can already have a decision. Check the event ID first. A repeated ID returns 409. If the database and diagnostic filesystem both fail, the fallback is the server log.

## Replay and evaluation

With the gateway running, use a fresh run ID for each dataset in the same database.

```sh
./bin/simulator -run study01 -seed 42 -streams 8 > study01.json
./bin/simulator -check study01.json
```

Keep the original report separately. The check compares the complete current audit chain to the saved head and count. Later legitimate writes also change that head. Compare immediately or retain the corresponding database snapshot. Rates are fractions. A null rate means its denominator was zero.

For two independent replays with default settings, run `./scripts/benchmark.sh data/benchmarks` from the root. This uses Bash and Python 3, so on Windows run it from WSL or Git Bash. It starts temporary isolated databases, checks both exports and replaces report1.json and report2.json in the output directory. The simulator itself needs neither Python nor an external network.

## API and fixtures

| Request | Contract |
|---|---|
| GET /healthz | HTTP process identity and status |
| POST /events | SRS section 3.2 JSON plus optional run_id. A valid event returns 200, event and decision IDs, risk_score, decision, triggered_rules with points, reason, policy hash, served and optional action with checks. |
| POST /mock/login or /mock/wallet | Same intake and directive contract, restricted to the corresponding event type. Mock services are in-process. |
| GET /api/summary, /api/events, /api/incidents | Counts, newest-first decisions with linked details, and incident records |
| GET /api/audit | Optional exact identity_id and entity_type with inclusive RFC 3339 from and to bounds |
| GET /api/integrity | Recomputed SHA-256 head and count, or 500 on integrity failure |
| GET /api/report?run_id=study01 | Run counts, rates, timing and database seal. Empty or unclassified runs and missing block actions return 422. |
| POST /api/demo | Bearer token and empty JSON object. Returns a fresh run_id. |
| PATCH /api/incidents/{id} | Bearer token and JSON such as `{"status":"reviewed"}`. Only open → reviewed → closed is valid. |

Use synthetic identifiers of 1–80 letters, digits, underscores or hyphens. Reserve identity `control` for probes. Required fields are event_id, identity_id, timestamp (RFC 3339, 1971–2200) and event_type (login_failure, login_success, transfer or transaction). Transfers also require a nonnegative amount and counterparty_id. Supply only ZMW and synthetic 203.0.113.x addresses. Keep all attributes synthetic. The engine derives history from accepted events and ignores supplied counts and labels.

Send `curl -sS -H 'Content-Type: application/json' --data-binary @fixtures/login.json http://127.0.0.1:8080/events`. In a clean session use the files in this order.

| Fixture | Expected result |
|---|---|
| login.json | 200 allow, 0 points |
| wallet.json | 200 flag, 45 points, open incident |
| invalid.json | 400 rejection, negative amount |
| duplicate.json | 409 rejection, original login unchanged |

Errors normally return an error string in JSON. Invalid credentials return 401, disallowed origins 403 and bodies above 64 KiB 413. Read endpoints and synthetic event submission are open to local clients. Use on a trusted, isolated laptop. The single analyst role does not distinguish individual operators.

## Build from source

Use Go 1.26+, Node 22.12+ or 24, npm and Make. SQLite is compiled in as pure Go, so no C compiler is needed. The Makefile and scripts assume a Unix shell. On Windows, build from WSL or Git Bash, or use a prebuilt bundle. Make prefers `.tools/go/bin/go` if present. First-time dependency installation needs a network or populated caches. The built demo requires no network downloads.

- `make setup` installs locked frontend dependencies and downloads Go modules. `make run` builds both executables and the dashboard and starts the server.
- `make api` and `make web` in separate terminals start development mode at http://127.0.0.1:5187 with API proxying to port 8080.
- Edit `config/policy.json` and restart the gateway to change weights, time windows, baseline or thresholds. Required baseline fields must be present. Zero weights disable individual contributions except R7, which must always reach the block threshold. The benchmark checks the shipped policy.
- `make test` runs Go tests, vet and the TypeScript/Vite build. For `make smoke`, first install Chromium if missing with `(cd web && npx playwright install chromium)`. Browser tests use disposable databases.
- `make benchmark` rebuilds and refreshes the two evidence reports. `make package` cross-builds the Linux, Windows and macOS bundles and their checksums under release/ from any one host. It needs `zip`. Set `TARGETS="linux/arm64"` or similar to build other platforms.

The source tree separates cmd/controlplane, cmd/simulator, internal/{gateway,engine,model,mock,scenario}, web, fixtures and config. The extracted bundle carries executables, assets, settings, demo fixtures, licenses and documentation. Development commands require the source tree.
