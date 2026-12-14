# Software Requirements Specification (SRS)

**Project Title:** White Cell — Autonomous Cyber Defence System for Risk-Based Threat Detection and Response in Digital Financial Services

**Document Version:** 1.0 (Aligned to Project Proposal v3)

**Author / Student:** Abigail Kalembe (Student No. 2300021), Bachelor of Cyber Security, Zambia University College of Technology (ZUT)

**Target Environment:** Simulated Digital Financial Services (Mobile Money Ecosystem)

---

## 1. Introduction

### 1.1 Purpose

This Software Requirements Specification (SRS) defines the complete functional, non-functional, data, interface, and verification requirements for the **White Cell** prototype. It translates the project's research objectives and architectural baseline into testable engineering specifications so that every research objective is demonstrably achieved and auditable.

### 1.2 Scope

White Cell is a standalone, transparent, and auditable autonomous cyber-defence reference prototype operating exclusively on synthetic events within a simulated mobile-money environment. The system implements a four-stage **Detect → Decide → Defend → Verify** pipeline comprising:

1. **Event Simulator (Go CLI):** Generates synthetic legitimate and malicious authentication/transaction scenarios.
2. **Mock Financial Applications:** Simulated login and mobile wallet services that emit events and enforce containment directives.
3. **Go Control Plane API:** Central gateway handling HTTP/JSON event intake, schema validation, orchestration, and dashboard API endpoints.
4. **Rule Evaluation & Risk Scoring Engine (In-process Go Package):** Evaluates predefined configurable rules and computes deterministic risk scores ($0\text{–}100$).
5. **Simulated Enforcement Component (Go, with optional Rust drop-in):** Applies block/restriction actions and executes active verification probes.
6. **SQLite Audit Database:** Append-only persistence layer storing events, decisions, actions, incidents, and tamper-evident audit records.
7. **React/TypeScript Monitoring Dashboard:** Analyst interface displaying live events, risk scores, incidents, and audit trails.

*Out of Scope:* Integration with live production mobile money networks (e.g., live MTN MoMo infrastructure), processing of real customer Personally Identifiable Information (PII), and unsupervised black-box machine learning models.

### 1.3 Objectives Traceability Matrix

*Note on Proposal Consistency:* While Section 1.7 of the proposal mentions six specific objectives, Section 1.2 explicitly defines **SO1–SO4**, and Section 3.4.7 references **SO6** for evaluation. To ensure complete coverage and zero ambiguity, this SRS maps **SO1–SO4** directly to their corresponding requirements and includes **SO5 (Auditability & Traceability)** and **SO6 (Empirical Evaluation)** to capture every deliverable specified in the proposal's conceptual framework and methodology.

| Objective ID | Objective Description | Corresponding Research Question | Linked Requirements | Verification Method |
| --- | --- | --- | --- | --- |
| **SO1** | Design a mechanism that detects suspicious security events using predefined, configurable rules. | RQ1 | FR-01, FR-02, FR-03, FR-04, NFR-05 | Schema validation unit tests; rule-trigger unit tests against synthetic payloads. |
| **SO2** | Implement a configurable risk-scoring mechanism that maps rule outcomes to allow, flag, or block decisions. | RQ2 | FR-05, FR-06, FR-07, NFR-01 | Deterministic scoring tests; threshold boundary tests ($39/40$, $69/70$, cap at $100$). |
| **SO3** | Develop automated response capabilities that block or restrict suspicious requests and simulated identities, and verify containment. | RQ3 | FR-08, FR-09, FR-10, FR-11, NFR-02 | End-to-end blocked request scenario tests; post-containment verification probe tests. |
| **SO4** | Design a dashboard for monitoring security events, risk scores, and incident status. | RQ4 | FR-12, FR-13, FR-14, FR-15, NFR-04 | API-to-UI integration tests; TypeScript build checks; analyst workflow walkthrough. |
| **SO5** *(Implied/Framework)* | Maintain a complete, tamper-evident, append-only audit trail for accountability and post-incident review. | — | FR-16, FR-17, NFR-03, NFR-07 | SQLite schema inspection; append-only enforcement tests; hash-chain verification. |
| **SO6** *(Section 3.4.7)* | Evaluate system effectiveness using repeatable metrics derived from synthetic scenarios and audit logs. | — | FR-18, FR-19, NFR-01 | Automated metric computation across labelled malicious and legitimate test suites. |

---

## 2. Overall Description

### 2.1 User Classes and Characteristics

* **Event Simulator / Mock Financial Applications (Automated Actors):** Submit JSON telemetry over HTTP (`POST /events`) and receive synchronous allow/flag/block enforcement directives.
* **Security Analyst:** Monitors real-time event streams, inspects risk score breakdowns and triggered rules, triages flagged or escalated incidents (`open` → `reviewed` → `closed`), and audits historical logs via the React/TypeScript dashboard.
* **System Administrator:** Manages rule definitions, rule weights, and decision thresholds in configuration files and accesses protected administrative endpoints using an API key/token.

### 2.2 Operating Environment & Constraints

* **Hardware Baseline:** Standard development laptop (Minimum: Dual-core $2\text{ GHz}$, $8\text{ GB}$ RAM, $20\text{ GB}$ free storage; Recommended: Quad-core $2.5\text{ GHz}$, $16\text{ GB}$ RAM, $50\text{ GB}$ SSD).
* **Software Stack:** Go (Control Plane, Engine, Simulator, Default Enforcement), Rust (optional drop-in enforcement binary adhering to the identical interface), React + TypeScript (Frontend), SQLite (Embedded relational database).
* **Architectural Constraint (Single Gateway):** Neither the React/TypeScript dashboard nor external actors may access SQLite directly. All reads and writes must pass exclusively through the Go Control Plane API.
* **Ethical & Data Constraint:** All identities, IP addresses (e.g., `203.0.113.0/24` documentation range), device IDs, and ZMW transaction amounts must be 100% synthetic. The `scenario_label` field is strictly reserved for post-test evaluation and must never be read by the Rule Evaluation Engine.

---

## 3. System Architecture & Data Specifications

### 3.1 End-to-End Processing Pipeline

Every incoming event must traverse the following deterministic state pipeline:


$$\text{Receive HTTP Event} \rightarrow \text{Validate Schema} \rightarrow \text{Evaluate Rules} \rightarrow \text{Compute Score } (0\text{–}100) \rightarrow \text{Map Decision} \rightarrow [\text{Defend \& Verify if Block}] \rightarrow \text{Append Audit Log}$$

### 3.2 Canonical Event Payload Specification

All event producers must submit JSON payloads conforming to the following structure:

```json
{
  "event_id": "evt-000123",
  "timestamp": "2027-01-20T09:15:30Z",
  "event_type": "login_failure",
  "identity_id": "user-demo-017",
  "source_ip": "203.0.113.25",
  "device_id": "dev-unknown-9",
  "channel": "mobile_app",
  "amount": null,
  "currency": "ZMW",
  "counterparty_id": null,
  "attributes": {
    "failed_attempts_5m": 6,
    "new_device": true
  },
  "scenario_label": "brute_force_demo"
}

```

### 3.3 SQLite Relational & Audit Schema

The persistence layer must implement six core tables:

1. `identities` (`identity_id` PK, `status` [`active` | `restricted`], `created_at`)
2. `events` (`event_id` PK, `timestamp`, `event_type`, `identity_id` FK, `source_ip`, `device_id`, `amount`, `currency`, `attributes_json`, `scenario_label`)
3. `decisions` (`decision_id` PK, `event_id` FK, `risk_score`, `decision` [`allow` | `flag` | `block`], `triggered_rules`, `reason`, `decided_at`)
4. `actions` (`action_id` PK, `decision_id` FK, `action_type` [`block_request` | `restrict_identity`], `outcome` [`applied` | `failed`], `verified` [0 | 1], `executed_at`)
5. `incidents` (`incident_id` PK, `decision_id` FK, `status` [`open` | `reviewed` | `closed`], `opened_at`)
6. `audit_log` (`audit_id` PK, `occurred_at`, `actor`, `entity_type`, `entity_id`, `detail`, `prev_hash`, `entry_hash`)

---

## 4. Functional Requirements

### 4.1 Stage 1: Detect (Intake, Validation & Rule Evaluation — SO1)

* **FR-01 (HTTP Event Intake):** The Go Control Plane API shall expose a `POST /events` REST endpoint accepting JSON-encoded security events from the Event Simulator and Mock Financial Applications.
* **FR-02 (Schema & Field Validation):** Upon receiving an event, the API shall validate required fields (`event_id`, `timestamp`, `event_type`, `identity_id`), data types, ISO-8601 timestamp formatting, and valid value ranges (e.g., non-negative transaction amounts).
* **FR-03 (Invalid Event Rejection):** If validation fails, the API shall immediately reject the request with HTTP `400 Bad Request`, record the rejection in `audit_log`, and halt further pipeline processing for that payload.
* **FR-04 (Configurable Rule Evaluation):** The Rule Evaluation Engine shall evaluate each valid event against an externalized, configurable rule set covering both authentication and transaction contexts. At minimum, the default rule set shall support:
* **R1:** $\ge 5$ failed logins for an identity within $5$ minutes (Default weight: $35$).
* **R2:** Login from a device ID not previously associated with the identity (Default weight: $15$).
* **R3:** Login occurring outside the identity's established normal operating hours (Default weight: $10$).
* **R4:** Transaction amount $> 3\times$ the identity's historical typical amount (Default weight: $25$).
* **R5:** $\ge 4$ transactions initiated by the identity within $2$ minutes (Default weight: $25$).
* **R6:** High-value transfer directed to a first-time counterparty ID (Default weight: $20$).
* **R7:** Identity status is already marked `restricted` in the `identities` table (Default weight: $100$).



### 4.2 Stage 2: Decide (Risk Scoring & Decision Mapping — SO2)

* **FR-05 (Deterministic Risk Score Calculation):** The engine shall compute an integer risk score bounded between $0$ and $100$ using the formula:

$$\text{Risk Score} = \min\left(100, \sum_{r \in \text{TriggeredRules}} \text{Weight}(r)\right)$$



The engine must ignore the `scenario_label` field during rule evaluation and scoring.
* **FR-06 (Threshold-Based Decision Mapping):** The engine shall map the computed risk score to one of three mutually exclusive decisions using configurable threshold ranges:
* **Allow ($0\text{–}39$):** Permit the request to proceed without containment.
* **Flag ($40\text{–}69$):** Permit the request (or hold per policy) and automatically generate an analyst incident (`status = 'open'`) in the `incidents` table.
* **Block ($70\text{–}100$):** Deny the request and trigger automated containment.


* **FR-07 (Explainable Decision Persistence):** Every decision shall be persisted in the `decisions` table alongside the exact list of `triggered_rules` and a human-readable `reason` string before any enforcement action executes.

### 4.3 Stage 3 & 4: Defend & Verify (Containment & Active Verification — SO3)

* **FR-08 (Automated Containment Execution):** When a `block` decision is reached, the Response Coordinator shall invoke the Simulated Enforcement Component via a standardized interface (`apply`) to:
1. Deny the active request (`block_request`).
2. Update the target identity's status to `restricted` (`restrict_identity`) when policy dictates.


* **FR-09 (Pluggable Enforcement Interface):** The enforcement interface (`apply` and `verify`) shall decouple the Go Control Plane from the enforcement implementation so that the default Go component can be swapped for a Rust implementation without modifying the API, engine, or database layers.
* **FR-10 (Post-Containment Active Verification):** Immediately following a block/restriction action, the Response Coordinator shall invoke `verify` on the enforcement component, which must dispatch two synthetic probes to the Mock Financial Application:
1. **Blocked Probe:** Confirms that subsequent requests from the restricted/blocked identity are actively denied.
2. **Control Probe:** Confirms that requests from a known legitimate control identity continue to be served normally.


* **FR-11 (Verification Failure Escalation):** If either verification probe fails (e.g., blocked identity is still permitted, or legitimate control identity is denied), the system shall set `verified = 0` in `actions`, automatically generate a high-priority escalation incident in `incidents`, and log the failure in `audit_log`.

### 4.4 Monitoring Dashboard & Administrative Controls (SO4)

* **FR-12 (Overview Metrics View):** The React/TypeScript dashboard shall display aggregate counts and distributions of `allowed`, `flagged`, and `blocked` events, plus open incident counts.
* **FR-13 (Live Event & Decision Inspector):** The dashboard shall display a live-updating table of processed events showing `event_id`, `timestamp`, `identity_id`, `event_type`, `risk_score`, `decision`, and the exact `triggered_rules` and `reason`.
* **FR-14 (Incident Management Workflow):** The dashboard shall list all generated incidents (from `flag` decisions and failed `verify` escalations) and allow an analyst to update incident status (`open` $\rightarrow$ `reviewed` $\rightarrow$ `closed`) via authenticated API calls.
* **FR-15 (Audit Trail Viewer & Filtering):** The dashboard shall provide a searchable/filterable view of `audit_log` records supporting filtering by `identity_id`, `entity_type`, and timestamp range.

### 4.5 Auditability, Simulation & Evaluation (SO5 & SO6)

* **FR-16 (Append-Only Audit Logging):** Every lifecycle state transition (validation rejection, decision creation, containment action, verification probe result, incident state change) shall insert an immutable row into `audit_log`. The application codebase shall contain no `UPDATE` or `DELETE` SQL statements targeting `audit_log` or `events`.
* **FR-17 (Tamper-Evident Hash Chaining):** Each new `audit_log` entry shall compute `entry_hash` over its payload concatenated with the preceding record's `prev_hash` (SHA-256) so that out-of-band database tampering can be detected.
* **FR-18 (Scripted Synthetic Scenario Simulator):** The Go CLI Event Simulator shall execute reproducible test suites containing labelled normal traffic and attack scenarios (e.g., credential brute force, new-device login, rapid transaction velocity, anomalous transfer amount).
* **FR-19 (Evaluation Metric Computation):** The system (via CLI evaluation script or API endpoint) shall compute and export the five core evaluation metrics directly from the SQLite database by comparing `decisions` and `actions` against ground-truth `scenario_label` values:
1. **Detection Rate:** $\frac{\text{Malicious events flagged or blocked}}{\text{Total malicious events}}$
2. **False-Positive Rate:** $\frac{\text{Legitimate events flagged or blocked}}{\text{Total legitimate events}}$
3. **Containment Success Rate:** $\frac{\text{Block actions with } \text{verified} = 1}{\text{Total block actions}}$
4. **Legitimate Availability:** $\frac{\text{Legitimate requests allowed}}{\text{Total legitimate requests}}$
5. **Decision Latency:** $\text{decided\_at} - \text{timestamp received}$ (measured in milliseconds).



---

## 5. Non-Functional Requirements

| ID | Category | Requirement Specification | Target / Acceptance Metric |
| --- | --- | --- | --- |
| **NFR-01** | **Performance** | End-to-end event evaluation (intake, validation, rule scoring, and decision persistence) must execute rapidly on standard laptop hardware without blocking concurrent simulation streams. | Mean decision latency $< 100\text{ ms}$ per event on recommended hardware (measured and reported during testing). |
| **NFR-02** | **Reliability** | The Control Plane must never silently drop accepted events. Database write failures or enforcement timeouts must return explicit HTTP `5xx` errors and record failure diagnostics. | $0\%$ silent event loss; $100\%$ of partial failures recorded in `actions` or `audit_log`. |
| **NFR-03** | **Security** | All API endpoints must enforce strict payload size limits, schema validation, and parameterised SQL queries (preventing SQL injection). Administrative and incident-mutation endpoints must require a valid API key/token. CORS must restrict origins to the local dashboard host. | Zero raw string-concatenated SQL queries; unauthorized admin calls rejected with HTTP `401`/`403`. |
| **NFR-04** | **Usability** | An analyst must be able to determine *why* an event was flagged or blocked (score, rules triggered, and threshold breached) directly from the UI without inspecting source code or raw database files. | $100\%$ of decisions display human-readable reasons and rule badges in the dashboard. |
| **NFR-05** | **Maintainability** | Rules, weights, and score thresholds must reside in external configuration files (e.g., JSON/YAML) rather than hardcoded logic. Core packages must maintain modular interfaces and automated Go unit tests. | Threshold or rule weight updates require zero recompilation of the scoring engine. |
| **NFR-06** | **Portability & Scope** | The prototype must run locally on Windows 10/11, Linux, or macOS without external cloud dependencies or internet access during demonstrations. | Full offline execution of simulator, API, SQLite, and dashboard on a single host. |
| **NFR-07** | **Auditability** | Every enforcement action and incident must be cryptographically and relationally traceable back to a specific `decision_id` and `event_id`. | $100\%$ referential integrity across `events` $\rightarrow$ `decisions` $\rightarrow$ `actions`/`incidents` $\rightarrow$ `audit_log`. |

---

## 6. Verification & Acceptance Criteria

To formally sign off on the prototype and confirm all objectives (**SO1–SO6**) are achieved, the following acceptance test suite must pass:

1. **Validation & Boundary Suite (SO1, SO2):**
* Malformed JSON or negative transaction amounts return `400 Bad Request` and create an `audit_log` entry.
* Events scoring $39$, $40$, $69$, and $70$ map strictly to `allow`, `flag`, `flag`, and `block`, respectively; events triggering multiple rules totaling $>100$ cap cleanly at $100$.


2. **End-to-End Attack Containment Suite (SO3, SO5):**
* Submitting a simulated brute-force sequence ($\ge 5$ failed logins in $5$ minutes) plus a new device triggers `R1` ($35$) + `R2` ($15$) = $50$ (`flag` + open incident); adding a high-value transfer or reaching threshold $\ge 70$ triggers `block`, sets `identities.status = 'restricted'`, denies a subsequent probe for that user, and passes a simultaneous probe for a legitimate control user (`verified = 1`).


3. **Verification Failure Resilience Test (SO3):**
* Simulating an enforcement failure (mock application fails to block a restricted ID) causes `verify` to detect the breach and automatically open an escalated incident.


4. **Dashboard & Audit Integrity Suite (SO4, SO5):**
* Dashboard accurately reflects event counts, displays rule breakdowns, transitions an incident from `open` to `closed`, and passes a hash-chain integrity check across all rows in `audit_log`.


5. **Benchmark Evaluation Run (SO6):**
* Running the full mixed synthetic scenario dataset outputs reproducible values for Detection Rate, False-Positive Rate, Containment Success Rate, Legitimate Availability, and Decision Latency.