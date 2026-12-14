# White Cell | Verification record

14 December 2026 · Linux x86-64 · Go 1.27.5 with CGO · Node 24.18.0 · Chromium via Playwright · [Source fingerprints](revision.txt)

All five suites were exercised in a Linux network namespace with only the loopback interface enabled. The local implementation tests passed. Hardware-specific acceptance remains qualified. No live services, production data or customer accounts were involved.

## A1 · Input and policy

[Go tests](go-tests.txt) cover the four fixture files, malformed JSON, missing fields, invalid timestamp, wrong type, negative amount, duplicate IDs, body limits and origin restrictions. They check the 39/40 and 69/70 boundaries, cap, invalid weights, configuration reload and label independence. The controller counts attempts in inclusive event-time windows. Tests compare exactly 300 and 301 seconds, and 120 and 121 seconds, across identities.

All synthetic identities begin from the same configured profile (known device dev-known, payee-known, typical ZMW 100 and 06:00–22:00 UTC with exclusive end). Per-identity history is derived on intake. Missing required baselines fail startup. Labels enter only post-run classification.

## A2 and A3 · Containment and recovery

The fifth failure on a new device raises a 50-point flag. The fourth transfer earns 70 points. A restricted follow-up earns 100. Both block actions reference the decision. Tests check an independently served control, a denied target and restriction persistence after restart. A substituted adapter observes a committed decision before apply. Target bypass, control denial and timeout tests check high-priority escalation. A closed database and an injected action write failure exercise 503 responses, replay of local diagnostics and restart recovery. Intentional errors in the Go log are test fixtures.

## A4 · Analyst and audit

[Browser results](browser.txt) cover health recovery, 360 and 1280 pixel layout bounds, counts, all 13 explanations, escalation, review and closure after refresh, and audit filters. [Race detector](race.txt) covers concurrent requests. The API rejects unauthorized mutations and skipped transitions. Go tests exercise SQLite immutability triggers, foreign keys, combined filters, modified records and truncation against a retained seal on temporary databases.

Audit IDs start at 1 in insertion order. The first previous hash is empty. Each digest uses SHA-256 over Go JSON for an ordered array of ID, time, actor, entity type, entity ID, detail, identity, event and decision, followed by the previous lowercase hex digest. Internal chain checks alone cannot detect a valid truncated prefix. Retain the separate end-of-run seal. The chain authenticates audit history subject to that trusted copy. It does not sign every underlying database field.

## A5 · Benchmark

[Run 1](report1.json) and [run 2](report2.json) each used eight parallel streams of 13 requests with seed 42, mixed-v1, fresh SQLite state and the same policy. Both matched the same ordered response digest. In each run all 104 submitted IDs returned matching directives, with 72 allows, 16 flags, 16 blocks and 184 audit entries. The gateway serializes decision writes to keep history and ordering consistent.

| Metric | Hand check per run | Result |
|---|---|---|
| Detection | 24 / 56 malicious events | 42.86% |
| False positives | 8 / 48 legitimate events | 16.67% |
| Verified containment | 16 / 16 block_request actions | 100% |
| Legitimate availability | 40 / 48 legitimate events with allow | 83.33% |
| Mean decision latency | Server receipt through decision commit, including queue time | 3.40 ms and 3.01 ms |

Each stream has five malicious failures, one malicious rapid high-value transfer and one restricted retry. The first four failures stay below threshold. The fifth is flagged and both later malicious requests block. Two legitimate logins and three purchases are allowed. One legitimate large gift is flagged. SRS availability counts only allow decisions even though flagged requests proceed. The dataset tests the pipeline and does not estimate real-world fraud prevalence.

Both means are under 100 ms on the available Intel Core i7-10510U laptop (1.80 GHz base, eight logical CPUs, roughly 15 GiB reported RAM, about 6 GiB free on NVMe). This differs from the recommended 2.5 GHz and 50 GB SSD baseline and available storage falls below the stated minimum. Repeat on matching hardware for formal NFR-01 sign-off. Windows and macOS were not tested. The optional Rust adapter was not built.
