# White Cell | Product requirements

**Autonomous Cyber Defence System for Risk-Based Threat Detection and Response in Digital Financial Services**

Implementation baseline 1.0 · 14 December 2026 · Abigail Kalembe, 2300021 · Bachelor of Cyber Security, Zambia University College of Technology

[Source SRS v1.0](SRS.md) · [Delivery tracker](TRACKER.md)

## Product outcome

A security analyst watching a simulated mobile-money service should be able to explain why a request went through, identify which requests need review and prove whether an automated block worked. The researcher must be able to reproduce those findings from a saved run.

The central test is whether White Cell can deny a suspicious request while keeping the service available to a legitimate user. A recorded block decision alone cannot establish that result. The mock service must demonstrate both outcomes.

## Who needs what

| User | Task | Successful outcome |
|---|---|---|
| Analyst | Investigate an alert and record a disposition | Find the event, see the score, rules, threshold and probe results, then review and close the incident with an attributable history. |
| Administrator | Change policy for a controlled experiment | Edit external configuration, validate it, restart locally and observe the expected change without compiling Go. |
| Researcher | Compare outcomes with synthetic ground truth | Replay a fixed dataset and obtain five metrics with supporting counts, timings and run settings. |
| Mock login and wallet services | Ask for a decision before completing a request | Receive an immediate directive, enforce it and answer independent checks of service behaviour. |

## Scope and delivery order

The first working demonstration is a synthetic login that returns a decision and leaves a traceable record. The second adds verified containment and the third lets an analyst investigate it. Final acceptance requires all five suites in the [tracker](TRACKER.md).

Run a Go simulator, mock login and wallet applications, Go control plane with an in-process rules engine, Go enforcement adapter, SQLite and React/TypeScript dashboard on one offline host. The control plane owns all database access, including evaluation reads. A Rust adapter is optional. A second implementation is unnecessary for sign-off if the interface passes a substitution test.

Use fabricated identities, devices, counterparties, documentation IP ranges and ZMW amounts only. Exclude live payment networks, real customer data, external cloud dependencies and black-box learning. This is a research prototype. Its results describe the chosen simulation.

## Required behaviour

### Detect suspicious events · SO1 / RQ1 · FR-01–04, NFR-05

Accept synchronous JSON at `POST /events` from both producers. Follow SRS §3.2 for field names and types. Require event ID, ISO-8601 timestamp, type and identity ID. Validate optional fields when present, allow a null login amount and reject negative amounts. Malformed or invalid input returns HTTP 400 with an audited reason and stops before scoring. Keep evaluation labels outside the engine input and policy history.

| Rule | Default condition for this identity | Points |
|---|---|---:|
| R1 | At least 5 failed logins in 5 minutes | 35 |
| R2 | Login device has no prior association | 15 |
| R3 | Login falls outside established hours | 10 |
| R4 | Transfer exceeds 3 times the typical amount | 25 |
| R5 | At least 4 transactions initiated in 2 minutes | 25 |
| R6 | High-value transfer to a first-time counterparty | 20 |
| R7 | Identity already restricted | 100 |

### Decide and explain · SO2 / RQ2 · FR-05–07, NFR-01

Sum each matched weight once and cap at 100. Validate non-negative integer weights and ordered thresholds on startup. Store the event-linked decision, exact matches, score, explanation and decision time before enforcement. Retain the applicable policy version so historic explanations survive configuration changes.

| Default score | Directive | Observable result |
|---|---|---|
| 0–39 | Allow | Request proceeds without containment. |
| 40–69 | Flag | Open an incident. Default permits the request. |
| 70–100 | Block | Deny the request and apply identity policy. |

A fifth failed login on an unfamiliar device during normal hours scores 35 + 15 = 50. The analyst sees an open incident. For a separate block test, seed a typical amount of ZMW 100 and three recent transfers. A fourth transfer of ZMW 1,200 to a new counterparty scores 25 + 25 + 20 = 70 under D2 below. A later request from the restricted identity triggers R7.

### Defend and verify · SO3 / RQ3 · FR-08–11, NFR-02

The coordinator calls `apply` to deny the request and, under the default, restrict the identity. Record each action and its outcome. Immediately call `verify` against the mock application. Check that it denies the target and serves a known legitimate control. Keep probes outside ordinary intake to avoid recursive decisions and benchmark contamination.

Only mark containment verified when application succeeds and both checks pass. For a failed check, retain both results, set verified to zero, open a high-priority incident and audit the failure. For an enforcement timeout or storage failure return an explicit 5xx. Preserve partial outcomes and reconcile before reporting success. See D5 for complete storage outages.

### Investigate and resolve · SO4 / RQ4 · FR-12–15, NFR-04

Show counts and proportions for each directive and a count of open incidents. Update the feed automatically. Each row identifies event, time, identity, type, score and directive. Show matched rule badges, weight contributions, threshold and plain-language reason for every decision, including an explicit no-match explanation. Link blocks to action and probe outcomes.

List flags and escalations with priority. Accept authenticated transitions from open to reviewed to closed. Audit the actor and change. Support audit searches by identity, entity type and time interval together. The analyst must complete the investigation using the UI alone.

### Preserve evidence · SO5 · FR-16–17, NFR-03, NFR-07

Use the six core tables in SRS §3.3. Keep events and audit entries immutable. Forbid application updates and deletes on either table. Record rejections, decisions, actions, each probe result, incident creation and status changes. Follow any action or incident through its decision to its event and related audit rows. A rejected payload may have only a request reference.

Schema additions include receipt time, channel, counterparty and run ID on events, policy version on decisions, priority on incidents and correlation IDs in audit detail. Preserve each probe outcome separately. Use foreign keys and serialize audit appends. Set each row's prev_hash to the previous entry_hash and hash the canonical row payload plus prev_hash with SHA-256. Document the initial value and row order. Verify against a separately retained run-end digest to detect truncation. Test on a disposable copy.

### Evaluate a run · SO6 · FR-18–19, NFR-01

Use a seeded Go CLI suite with normal activity, repeated failures, unfamiliar devices, rapid transfers and unusual amounts. Freeze the scenario-to-class mapping before testing. Join labels only during evaluation through the control plane. Report unclassified records separately and fail an incomplete benchmark. Exclude setup, probes and invalid submissions from decision metrics.

| Measure | Calculation for one run |
|---|---|
| Detection rate | Malicious events flagged or blocked / malicious events |
| False-positive rate | Legitimate events flagged or blocked / legitimate events |
| Containment success | Verified block_request actions / all block_request actions, counting failed attempts and excluding secondary restrictions |
| Legitimate availability | Legitimate events with allow decisions / legitimate events, even when policy permits flagged requests |
| Decision latency | Mean milliseconds from server receipt to persisted decision, excluding enforcement and probes |

Export counts and denominators alongside rates. Report undefined ratios as N/A. Save seed, starting state, build, configuration, dataset version, concurrency and hardware. Replay from clean state and compare decisions and counts. Report measured timings separately. Mean latency must be below 100 ms on recommended hardware. The SRS sets no minimum percentage for the four research rates.

## Release conditions

- **Reliability** — Reconcile every accepted ID. Require zero silent losses and evidence for every partial failure. Exercise concurrent streams, write failures and enforcement timeouts.
- **Access** — Limit payloads, validate inputs, parameterize SQL and restrict CORS to the local dashboard origin. Require a valid token for administrative and incident changes. Reject unauthorized requests with 401 or 403.
- **Portability** — Demonstrate offline startup on a supported Windows 10/11, Linux or macOS host. Record the tested OS. Minimum hardware is dual-core 2 GHz, 8 GB RAM and 20 GB free. Benchmark on quad-core 2.5 GHz, 16 GB RAM and 50 GB SSD or document any deviation.
- **Evidence** — Require automated Go tests, a TypeScript build, analyst walkthrough, complete relational traceability and a passing chain check. Retain the five suite results with the tested revision.

## Implementation decisions

These engineering defaults resolve gaps in the SRS for the local prototype. They do not imply academic approval. See the [verification record](docs/evidence/acceptance.md).

| ID | Default | Reason |
|---|---|---|
| D1 | Score one event at a time. Use history for rule conditions only. | Login weights top out at 60 for an active identity. A transfer needs its own qualifying rules to reach 70. |
| D2 | Seed known devices, counterparties, typical amounts and normal hours in UTC. Set high value at ZMW 1,000 or more. Count the current event and include the exact window start. | Makes tests repeatable. The default profile uses ZMW 100 and 06:00–22:00 UTC. Missing required baselines prevent startup. |
| D3 | Permit flags and restrict every blocked identity for the demo. | A request-only denial cannot guarantee that a later identity probe will fail. |
| D4 | Reject duplicate event IDs with an audited 409 and no repeat action. Use server receipt time for latency and synthetic event time for windows. | Avoid double counting and distorted timings during replay. |
| D5 | On complete database outage, return 5xx and retain local failure diagnostics for audited replay after recovery. | The unavailable database cannot record its own outage. Require reconciliation before sign-off. |
| D6 | Use the hash linkage and additive schema fields above. | The SRS wording about the previous hash is ambiguous and its table list omits fields needed for measurement and triage. |

SO1–SO4 follow the proposal mapping supplied in the SRS. SO5 and SO6 retain the SRS framework and evaluation labels pending academic confirmation.
