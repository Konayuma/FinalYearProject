# White Cell | Delivery tracker

[PRD](PRD.md) · [SRS](SRS.md) · Baseline 14 December 2026

**21 of 21 engineering tasks implemented.** A1–A4 passed. A5 passed locally with a hardware qualification. Formal NFR-01 acceptance requires a repeat on recommended hardware. SO5–SO6 remain the SRS working labels pending academic confirmation.

[Run the prototype](README.md) · [Verification record](docs/evidence/acceptance.md) · [Run 1](docs/evidence/report1.json) · [Run 2](docs/evidence/report2.json)

## M1 · First decision and audit record

| ID | State | Needs | Work and completion check | SRS | Owner / date / evidence |
|---|---|---|---|---|---|
| W01 | Done | — | Resolve D1–D6 below and record the objective numbering decision. Update PRD and test examples together. | SO1–SO6 | 14 Dec 2026 · [Evidence](docs/evidence/acceptance.md) |
| W02 | Done | — | Set up Go modules, React/TypeScript app and local test commands. Document how to start both and verify a local health check. | NFR-05, NFR-06 | 14 Dec 2026 · [Checks](docs/evidence/W02.md) |
| W03 | Done | W01, W02 | Define event, decision and error contracts. Check in synthetic login, wallet, invalid and duplicate fixtures with expected responses. | FR-01, FR-02, FR-07 | 14 Dec 2026 · [Evidence](docs/evidence/go-tests.txt) |
| W04 | Done | W03 | Create SQLite migrations and seed data. Verify all six tables, foreign keys, receipt time, incident priority and event-to-audit lookup on a fresh database. | FR-16, NFR-07 | 14 Dec 2026 · [Evidence](docs/evidence/go-tests.txt) |
| W05 | Done | W04 | Implement append-only writes and chain verification. Test concurrent appends, forbidden changes, altered rows and missing tail against saved digest. | FR-16, FR-17 | 14 Dec 2026 · [Evidence](docs/evidence/go-tests.txt) |
| W06 | Done | W05 | Implement POST /events validation. Test required fields, types, timestamp, amount and duplicates. Confirm rejected events stop with an audit record. | FR-01, FR-02, FR-03 | 14 Dec 2026 · [Evidence](docs/evidence/go-tests.txt) |
| W07 | Done | W03 | Load external rules and thresholds. Unit-test weights, invalid settings, boundary scores and cap. Change a weight without rebuilding. | FR-05, FR-06, NFR-05 | 14 Dec 2026 · [Evidence](docs/evidence/go-tests.txt) |
| W08 | Done | W06, W07 | Connect login rules R1–R3 and R7. Demonstrate a normal allow and a 50-point flag with one open incident. Confirm identical decisions after changing labels. | FR-04, FR-05, FR-06, FR-07 | 14 Dec 2026 · [Evidence](docs/evidence/go-tests.txt) |

## M2 · Verified containment

| ID | State | Needs | Work and completion check | SRS | Owner / date / evidence |
|---|---|---|---|---|---|
| W09 | Done | W08 | Implement R4–R6. Test amount equality and excess, time limits, first-time payees and separate identities. Show the 70-point transfer. | FR-04, FR-05 | 14 Dec 2026 · [Evidence](docs/evidence/go-tests.txt) |
| W10 | Done | W03 | Connect mock login and wallet services to the gateway. Confirm both submit synthetic events and honour directives with no SQLite access. | FR-01, FR-08 | 14 Dec 2026 · [Evidence](docs/evidence/go-tests.txt) |
| W11 | Done | W09, W10 | Implement Go apply and verify contracts. Substitute a test adapter. Prove decision persistence precedes denial and restriction. | FR-07, FR-08, FR-09 | 14 Dec 2026 · [Evidence](docs/evidence/go-tests.txt) |
| W12 | Done | W11 | Run target and control probes. Persist both results and escalate either failure with high priority. Verify no probe creates a new scoring loop. | FR-10, FR-11, FR-16 | 14 Dec 2026 · [Evidence](docs/evidence/go-tests.txt) |
| W13 | Done | W12 | Exercise write outages, enforcement timeout and recovery. Reconcile submitted IDs, explicit 5xx responses and all partial failure records. | NFR-02, NFR-07 | 14 Dec 2026 · [Evidence](docs/evidence/go-tests.txt) |

## M3 · Analyst workflow

| ID | State | Needs | Work and completion check | SRS | Owner / date / evidence |
|---|---|---|---|---|---|
| W14 | Done | W06 | Apply request limits, local CORS, input checks, parameterized queries and token guards. Test unauthorized admin changes and oversized input. | NFR-03 | 14 Dec 2026 · [Evidence](docs/evidence/go-tests.txt) |
| W15 | Done | W12, W14 | Expose summary, event, incident and audit queries. Test combined filters, authenticated transitions, invalid transitions and actor history. | FR-12, FR-13, FR-14, FR-15, FR-16, NFR-03 | 14 Dec 2026 · [Evidence](docs/evidence/go-tests.txt) |
| W16 | Done | W15 | Build live overview and inspector. Compare counts and distributions with fixtures. Check every row for score, matches, reason and threshold. | FR-12, FR-13, NFR-04 | 14 Dec 2026 · [Evidence](docs/evidence/browser.txt) |
| W17 | Done | W16 | Build incident and audit views. Review and close a flag, inspect an escalation, filter its history and confirm persistence after refresh. Save build and browser results. | FR-14, FR-15, NFR-04, NFR-07 | 14 Dec 2026 · [Evidence](docs/evidence/browser.txt) |

## M4 · Reproducible evaluation and handover

| ID | State | Needs | Work and completion check | SRS | Owner / date / evidence |
|---|---|---|---|---|---|
| W18 | Done | W10 | Build seeded Go CLI scenarios and class manifest. Replay normal and suspicious activity twice from identical state and compare event sequences. | FR-18 | 14 Dec 2026 · [Evidence](docs/evidence/report1.json) |
| W19 | Done | W12, W18 | Export five run-scoped metrics through the control plane. Check against hand counts, empty denominators, unknown labels and exclusions. | FR-19, NFR-01 | 14 Dec 2026 · [Evidence](docs/evidence/report1.json) |
| W20 | Done | W13, W19 | Run mixed concurrent streams twice. Save hardware, load, configuration, counts, mean latency and reconciliation report. Explain any difference. | FR-18, FR-19, NFR-01, NFR-02 | 14 Dec 2026 · [Evidence](docs/evidence/report1.json) |
| W21 | Done | W17, W20 | Package offline assets, setup, clean reset and demo instructions. Start on one disconnected host and execute A1–A5. Attach results and record limitations. | NFR-06, SO1–SO6 | 14 Dec 2026 · [Evidence](docs/evidence/acceptance.md) |

## Decision log · W01

[Implementation defaults](PRD.md#implementation-decisions) adopted for the prototype on 14 December 2026. Academic approval is recorded separately.

| Decision | Affects | Resolution |
|---|---|---|
| D1 · Per-event scoring and separate block example | W07–W09 | Score each event independently. Use R4–R6 for the 70-point transfer. |
| D2 · Baselines, time windows and high-value amount | W03, W08, W09 | Use configured UTC profiles and inclusive windows. Require baseline settings. |
| D3 · Flag handling and restriction policy | W08, W11, W12 | Serve flags and restrict on every block. |
| D4 · Duplicate IDs and timestamps | W03, W06, W19 | Audit duplicate IDs with 409. Use server receipt through commit. |
| D5 · Storage failure and recovery evidence | W05, W13 | Return 503 and recover local diagnostics on restart. |
| D6 · Additional fields and hash linkage | W04, W05 | Use the prior entry digest, foreign keys and correlation fields. |
| Academic review · SO5 and SO6 numbering | Final report | Retain the SRS numbering. External confirmation outstanding. |

## Acceptance register

Record Pass or Fail with the tested revision, date and evidence link. All five must pass for release. Use a fresh synthetic dataset per suite.

| Suite | Objective | Pass condition | Result | Evidence |
|---|---|---|---|---|
| A1 · Validation and scoring | SO1, SO2 | Malformed and negative inputs produce audited 400s without decisions. Scores 39/40/69/70 map to allow/flag/flag/block. Excess caps at 100. Label changes have no effect. | Pass | [Results](docs/evidence/acceptance.md) |
| A2 · Containment | SO3, SO5 | R1 + R2 opens a flag at 50. A qualifying 70-point transfer blocks and restricts. Target denied, control served, verified = 1. Trace both actions to the event. | Pass | [Results](docs/evidence/acceptance.md) |
| A3 · Failure handling | SO3 | Independently simulate target acceptance and control denial. Each records verified = 0, an audit entry and a high-priority incident. Check W13 recovery evidence. | Pass | [Results](docs/evidence/acceptance.md) |
| A4 · Analyst and audit | SO4, SO5 | Counts match fixtures, all explanations are visible, unauthorized changes fail, open → reviewed → closed persists, filters retrieve history and intact chain passes. Altered copy fails. | Pass | [Results](docs/evidence/acceptance.md) |
| A5 · Evaluation | SO6 | Replay yields matching decisions and four rates with hand-checked denominators. Report timing for both runs. Mean below 100 ms on recommended hardware and no silent loss. | Local pass, hardware repeat pending | [Results](docs/evidence/acceptance.md) |
