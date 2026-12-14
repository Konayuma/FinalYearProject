import { useEffect, useState, useRef } from "react";
import { createRoot } from "react-dom/client";
import {
  Activity,
  ShieldCheck,
  ShieldAlert,
  ShieldBan,
  Inbox,
  Play,
  RefreshCw,
  Search,
  ChevronRight,
  LockKeyhole,
  ClipboardList,
  Radio,
  CheckCircle2,
  X,
  ArrowRight,
  Download,
} from "lucide-react";
import "@fontsource-variable/manrope/index.css";
import "@fontsource/ibm-plex-mono/latin-400.css";
import "./style.css";

type EventRow = {
  event_id: string;
  identity_id: string;
  event_type: string;
  timestamp: string;
  amount: number | null;
  decision: "allow" | "flag" | "block";
  risk_score: number;
  reason: string;
  policy: string;
  decision_id: string;
  triggered_rules: { id: string; name: string; points: number }[];
  action?: {
    verified: boolean;
    applied: boolean;
    checks: { target_denied: boolean; control_served: boolean };
  };
  incident_id: string;
  priority: string;
  status: string;
  run_id: string;
};
type Log = {
  audit_id: number;
  occurred_at: string;
  entity_type: string;
  entity_id: string;
  identity_id: string;
  detail: string;
  actor: string;
  entry_hash: string;
  event_id: string;
};
type Seal = { head: string; count: number };
type Page = "Events" | "Incidents" | "Audit trail";
const navigation = [
  ["Events", Activity],
  ["Incidents", Inbox],
  ["Audit trail", ClipboardList],
] as const;
const labels = { allow: "Allowed", flag: "Flagged", block: "Blocked" };
const titles = {
  Events: "Security overview",
  Incidents: "Incident queue",
  "Audit trail": "Audit trail",
};
const types: Record<string, string> = {
  login_failure: "Failed login",
  login_success: "Login (valid credentials)",
  transfer: "Transfer",
  transaction: "Transaction",
};
const capital = (s: string) => s[0].toUpperCase() + s.slice(1);
class ApiError extends Error {
  constructor(
    message: string,
    public status: number,
  ) {
    super(message);
  }
}
const message = (e: unknown) => (e instanceof Error ? e.message : String(e));
const when = (s: string) =>
  new Date(s).toLocaleString("en-GB", {
    timeZone: "UTC",
    day: "2-digit",
    month: "short",
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
  });
async function get<T>(path: string, options?: RequestInit): Promise<T> {
  let response: Response;
  try {
    response = await fetch(path, {
      ...options,
      cache: "no-store",
      signal: AbortSignal.timeout(5000),
    });
  } catch (e) {
    throw new Error(
      e instanceof DOMException && e.name === "TimeoutError"
        ? "The server took longer than 5 seconds to respond. Try again."
        : "Can't reach the White Cell server. Check that it is still running.",
    );
  }
  const body = await response.json().catch(() => ({}));
  if (!response.ok)
    throw new ApiError(
      body.error || `The server returned an error (HTTP ${response.status}).`,
      response.status,
    );
  return body;
}

function App() {
  const [page, setPage] = useState<Page>("Events");
  const [events, setEvents] = useState<EventRow[]>([]);
  const [logs, setLogs] = useState<Log[]>([]);
  const [selected, select] = useState("");
  const [query, setQuery] = useState("");
  const [filter, setFilter] = useState("");
  const [identity, setIdentity] = useState("");
  const [kind, setKind] = useState("");
  const [from, setFrom] = useState("");
  const [to, setTo] = useState("");
  const [status, setStatus] = useState("Checking");
  const [tick, refresh] = useState(0);
  const [seal, setSeal] = useState<Seal>();
  const [error, setError] = useState("");
  const [readError, setReadError] = useState("");
  const [token, setToken] = useState("");
  const [pending, setPending] = useState("");
  const [busy, setBusy] = useState(false);
  const dialog = useRef<HTMLDialogElement>(null);
  const audit = page === "Audit trail";
  const incidents = page === "Incidents";
  useEffect(() => {
    let active = true;
    let timer: number;
    const load = async () => {
      try {
        const health = await get<{ service: string; status: string }>(
          "/healthz",
        );
        if (health.service !== "white-cell" || health.status !== "ok")
          throw Error();
        if (!active) return;
        setStatus("Connected");
      } catch {
        if (active) setStatus("Unavailable");
        return;
      }
      try {
        const items = await get<EventRow[]>("/api/events");
        if (active) setEvents(items);
        if (audit) {
          const params = new URLSearchParams({
            identity_id: identity,
            entity_type: kind,
            from: from ? new Date(from + "Z").toISOString() : "",
            to: to ? new Date(to + "Z").toISOString() : "",
          });
          const [entries, check] = await Promise.all([
            get<Log[]>("/api/audit?" + params),
            get<Seal>("/api/integrity"),
          ]);
          if (active) {
            setLogs(entries);
            setSeal(check);
          }
        }
        if (active) setReadError("");
      } catch (e) {
        if (active) {
          setSeal(undefined);
          setReadError(message(e));
        }
      }
    };
    async function poll() {
      await load();
      if (active) timer = window.setTimeout(poll, 3000);
    }
    void poll();
    return () => {
      active = false;
      clearTimeout(timer);
    };
  }, [tick, audit, identity, kind, from, to]);
  useEffect(() => {
    document.title = "White Cell · " + titles[page];
  }, [page]);
  function navigate(p: Page, id = "") {
    setPage(p);
    setFilter("");
    setQuery("");
    select("");
    setError("");
    setIdentity(id);
    setKind("");
    setFrom("");
    setTo("");
    setLogs([]);
    setSeal(undefined);
  }
  async function mutate(path: string, key = token) {
    if (!key) {
      setPending(path);
      dialog.current?.showModal();
      return;
    }
    setBusy(true);
    setError("");
    try {
      const demo = path === "demo";
      const [id, status] = path.split("/");
      await get(demo ? "/api/demo" : "/api/incidents/" + id, {
        method: demo ? "POST" : "PATCH",
        headers: {
          Authorization: "Bearer " + key,
          "Content-Type": "application/json",
        },
        body: JSON.stringify(demo ? {} : { status }),
      });
      setToken(key);
      if (demo) navigate("Events");
      refresh((n) => n + 1);
    } catch (e) {
      const code = e instanceof ApiError ? e.status : 0;
      if (code === 401) setToken("");
      if (code === 409) refresh((n) => n + 1);
      setError(
        code === 401
          ? "That token wasn't accepted. Copy it again from data/analyst.token and retry."
          : code === 409
            ? "This incident has already moved on. The queue now shows its current status."
            : message(e),
      );
    } finally {
      setBusy(false);
    }
  }
  async function exportRun(run: string) {
    setBusy(true);
    setError("");
    try {
      const response = await fetch("/api/report?run_id=" + run, {
        cache: "no-store",
        signal: AbortSignal.timeout(5000),
      });
      const text = await response.text();
      if (response.status === 422)
        throw new Error(
          "This run can't be exported yet: its metrics are incomplete because some events are unclassified or a block has no recorded action.",
        );
      if (!response.ok)
        throw new Error(
          `Couldn't export run ${run} (HTTP ${response.status}). Try again.`,
        );
      const link = document.createElement("a");
      link.href = URL.createObjectURL(
        new Blob([text], { type: "application/json" }),
      );
      link.download = run + ".json";
      link.click();
      URL.revokeObjectURL(link.href);
    } catch (e) {
      setError(
        e instanceof DOMException || e instanceof TypeError
          ? "Can't reach the White Cell server, so the export didn't start. Check that it is still running."
          : message(e),
      );
    } finally {
      setBusy(false);
    }
  }
  const open = events.filter((e) => e.status === "open").length;
  const counts = events.reduce(
    (c, e) => {
      c[e.decision]++;
      return c;
    },
    { allow: 0, flag: 0, block: 0 },
  );
  const rows = events.filter(
    (e) =>
      (!incidents || e.incident_id) &&
      (!filter || filter === (incidents ? e.status : e.decision)) &&
      [e.identity_id, e.event_id, e.event_type, e.incident_id, e.reason]
        .join(" ")
        .toLowerCase()
        .includes(query.toLowerCase()),
  );
  const current = rows.find((e) => e.event_id === selected) || rows[0];
  const narrowed = Boolean(filter || query);
  const filtered = Boolean(identity || kind || from || to);
  const task =
    pending === "demo"
      ? "run the demo"
      : pending.endsWith("/closed")
        ? "close this incident"
        : "mark this incident reviewed";
  const metrics = [
    ["Allowed", counts.allow, "allow", ShieldCheck],
    ["Flagged", counts.flag, "flag", ShieldAlert],
    ["Blocked", counts.block, "block", ShieldBan],
    ["Open incidents", open, "open", Inbox],
  ] as const;
  return (
    <>
      <header>
        <div className="wrap top">
          <div className="brand">
            <svg width="32" height="36" viewBox="0 0 32 36" aria-hidden="true">
              <path fill="#42e1b1" d="M16 0 32 9v18l-16 9L0 27V9Z" />
              <path
                fill="none"
                stroke="#082e31"
                strokeWidth="3"
                d="m6 13 5 12 5-10 5 10 5-12"
              />
            </svg>
            White Cell
          </div>
          <nav>
            {navigation.map(([p, Icon]) => (
              <button
                key={p}
                aria-current={p === page ? "page" : undefined}
                onClick={() => navigate(p)}
              >
                <Icon />
                {p}
              </button>
            ))}
          </nav>
          <div className="connection">
            <span role="status" className={status}>
              <i />
              {status}
            </span>
            <button
              aria-label="Check again"
              title="Check again"
              onClick={() => refresh((n) => n + 1)}
            >
              <RefreshCw />
            </button>
          </div>
        </div>
      </header>
      <main className="wrap">
        <div className="line title">
          <div>
            <div className="eyebrow">
              <Radio /> LOCAL SIMULATION · MOBILE MONEY
            </div>
            <h1>{titles[page]}</h1>
          </div>
          <div className="actions">
            {token && (
              <button
                title="Forget the analyst token in this tab"
                onClick={() => setToken("")}
              >
                <LockKeyhole />
                Lock
              </button>
            )}
            <button
              className="primary"
              disabled={busy}
              title="Add 13 synthetic events"
              onClick={() => mutate("demo")}
            >
              <Play />
              {busy ? "Working…" : "Run demo"}
            </button>
          </div>
        </div>
        {status === "Unavailable" && (
          <p role="alert">
            Can't reach the White Cell server, so these records may be out of
            date. Check that <code>./bin/controlplane</code> is still running.
          </p>
        )}
        {(error || readError) && <p role="alert">{error || readError}</p>}
        {!audit && (
          <div className="metrics">
            {metrics.map(([label, n, key, Icon]) => (
              <button
                key={key}
                className={key}
                onClick={() => {
                  navigate(key === "open" ? "Incidents" : "Events");
                  setFilter(key);
                }}
              >
                <span>
                  <Icon />
                  {label}
                </span>
                <b>{n}</b>
                <small>
                  {key === "open"
                    ? "Needs review"
                    : events.length
                      ? ((n / events.length) * 100).toFixed(1) + "% of events"
                      : "No events yet"}
                </small>
              </button>
            ))}
          </div>
        )}
        {audit ? (
          <section>
            <div className="line">
              <h2>Audit records · {logs.length}</h2>
              {seal && status === "Connected" && (
                <span className="verified" title={seal.head}>
                  <CheckCircle2 />
                  Chain verified · {seal.count} entries
                </span>
              )}
            </div>
            <div className="filters">
              <label>
                Identity
                <input
                  placeholder="Exact identity ID"
                  value={identity}
                  onChange={(e) => setIdentity(e.target.value)}
                />
              </label>
              <label>
                Record type
                <select value={kind} onChange={(e) => setKind(e.target.value)}>
                  <option value="">All record types</option>
                  {[
                    "decision",
                    "action",
                    "probe",
                    "incident",
                    "rejection",
                    "failure",
                    "recovery",
                  ].map((k) => (
                    <option key={k} value={k}>
                      {capital(k)}
                    </option>
                  ))}
                </select>
              </label>
              <label>
                From UTC
                <input
                  type="datetime-local"
                  step="1"
                  value={from}
                  onChange={(e) => setFrom(e.target.value)}
                />
              </label>
              <label>
                To UTC
                <input
                  type="datetime-local"
                  step="1"
                  value={to}
                  onChange={(e) => setTo(e.target.value)}
                />
              </label>
              <button
                disabled={!filtered}
                onClick={() => navigate("Audit trail")}
              >
                Clear filters
              </button>
            </div>
            <div className="scroll">
              <table>
                <thead>
                  <tr>
                    {["Time · UTC", "Type", "Identity", "Actor", "Record"].map(
                      (x) => (
                        <th key={x}>{x}</th>
                      ),
                    )}
                  </tr>
                </thead>
                <tbody>
                  {logs.map((l) => (
                    <tr key={l.audit_id}>
                      <td>{when(l.occurred_at)}</td>
                      <td>{capital(l.entity_type)}</td>
                      <td>
                        <code>{l.identity_id || "—"}</code>
                      </td>
                      <td>{l.actor}</td>
                      <td>
                        <details>
                          <summary>
                            {l.detail
                              .split(" · ")
                              .slice(
                                0,
                                l.entity_type === "decision" ? 1 : undefined,
                              )
                              .join(" · ")}
                          </summary>
                          <code>
                            {l.entity_id}
                            <br />
                            {l.event_id}
                            <br />
                            SHA-256 {l.entry_hash}
                          </code>
                        </details>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
            {!logs.length && (
              <p className="empty">
                {filtered
                  ? "No audit records match these filters. Widen the time range or select Clear."
                  : "No audit records yet. Every decision, action and incident change is recorded here."}
              </p>
            )}
          </section>
        ) : (
          <div className={current ? "grid" : ""}>
            <section>
              <div className="line">
                <h2>
                  {incidents ? "Incidents" : "Event stream"}{" "}
                  <small>{rows.length}</small>
                </h2>
                <small>Times in UTC · Refreshes every 3 s</small>
              </div>
              <div className="filters">
                <div className="search">
                  <Search />
                  <input
                    aria-label="Search records"
                    type="search"
                    placeholder="Search by identity, event ID or reason"
                    value={query}
                    onChange={(e) => setQuery(e.target.value)}
                  />
                </div>
                <select
                  aria-label={
                    incidents ? "Filter by status" : "Filter by decision"
                  }
                  value={filter}
                  onChange={(e) => setFilter(e.target.value)}
                >
                  <option value="">
                    All {incidents ? "statuses" : "decisions"}
                  </option>
                  {(incidents
                    ? ["open", "reviewed", "closed"]
                    : ["allow", "flag", "block"]
                  ).map((x) => (
                    <option key={x} value={x}>
                      {x in labels
                        ? labels[x as keyof typeof labels]
                        : capital(x)}
                    </option>
                  ))}
                </select>
              </div>
              <div className="scroll">
                <table>
                  <thead>
                    <tr>
                      <th>Event / Identity</th>
                      <th>Time · UTC</th>
                      <th>Risk</th>
                      <th>{incidents ? "Status" : "Decision"}</th>
                      <th aria-label="Inspect" />
                    </tr>
                  </thead>
                  <tbody>
                    {rows.map((e) => (
                      <tr
                        key={e.event_id}
                        className={current === e ? "selected" : ""}
                        onClick={() => {
                          select(e.event_id);
                          if (window.matchMedia("(max-width: 1020px)").matches)
                            document
                              .querySelector(".inspector")
                              ?.scrollIntoView({ block: "start" });
                        }}
                      >
                        <td>
                          <button
                            className="event"
                            aria-label={"Inspect " + e.event_id}
                          >
                            {types[e.event_type] || e.event_type}
                            {e.priority === "high" && <strong> · HIGH</strong>}
                          </button>
                          <code>{e.identity_id}</code>
                          <code className="event-id">{e.event_id}</code>
                        </td>
                        <td>{when(e.timestamp)}</td>
                        <td>
                          <span className="score">{e.risk_score}</span>
                        </td>
                        <td>
                          <span className={"pill " + e.decision}>
                            {incidents ? e.status : labels[e.decision]}
                          </span>
                        </td>
                        <td>
                          <ChevronRight />
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
              {!rows.length && (
                <div className="empty">
                  <Activity />
                  <h2>
                    {narrowed
                      ? "No matching records"
                      : incidents
                        ? "No incidents yet"
                        : "No events yet"}
                  </h2>
                  <p>
                    {narrowed
                      ? "Nothing matches this search and filter."
                      : incidents
                        ? "Flagged events and failed containment checks open an incident here."
                        : "Select Run demo to add 13 synthetic events, or send your own from the simulator."}
                  </p>
                  {narrowed && (
                    <button
                      onClick={() => {
                        setFilter("");
                        setQuery("");
                      }}
                    >
                      Clear search and filter
                    </button>
                  )}
                </div>
              )}
            </section>
            {current && (
              <section className="inspector">
                <div className="line">
                  <h2>Decision details</h2>
                  <span className={"pill " + current.decision}>
                    {labels[current.decision]}
                  </span>
                </div>
                <div className="body">
                  <div className="risk">
                    <b>{current.risk_score}</b> / 100 · Risk score
                  </div>
                  <div
                    className="meter"
                    role="meter"
                    aria-label="Risk score"
                    aria-valuemin={0}
                    aria-valuemax={100}
                    aria-valuenow={current.risk_score}
                  >
                    <div
                      className={current.decision}
                      style={{
                        transform: `scaleX(${current.risk_score / 100})`,
                      }}
                    />
                  </div>
                  <p>{current.reason}</p>
                  {current.triggered_rules.map((r) => (
                    <div key={r.id} className="rule">
                      <code>{r.id}</code>
                      {r.name}
                      <b>+{r.points}</b>
                    </div>
                  ))}
                  {current.action && (
                    <div className="blockinfo">
                      <h3>
                        {current.action.verified
                          ? "Containment verified"
                          : "Verification failed"}
                      </h3>
                      <p>
                        Restriction{" "}
                        {current.action.applied ? "applied" : "not applied"} ·
                        Blocked identity{" "}
                        {current.action.checks.target_denied
                          ? "denied on re-test"
                          : "not denied on re-test"}{" "}
                        · Control identity{" "}
                        {current.action.checks.control_served
                          ? "still served"
                          : "not served"}
                      </p>
                    </div>
                  )}
                  {current.incident_id && (
                    <div className="blockinfo">
                      <h3>
                        {current.priority === "high"
                          ? "High priority"
                          : "Incident"}{" "}
                        · {current.status}
                      </h3>
                      <code>{current.incident_id}</code>
                      {current.status !== "closed" && (
                        <button
                          disabled={busy}
                          className="primary"
                          onClick={() =>
                            mutate(
                              current.incident_id +
                                "/" +
                                (current.status === "open"
                                  ? "reviewed"
                                  : "closed"),
                            )
                          }
                        >
                          {current.status === "open"
                            ? "Mark reviewed"
                            : "Close incident"}
                          <ArrowRight />
                        </button>
                      )}
                    </div>
                  )}
                  <dl>
                    {[
                      ["Event ID", current.event_id],
                      ["Identity", current.identity_id],
                      ["Decision ID", current.decision_id],
                      ["Event time (UTC)", current.timestamp],
                      ["Policy hash", current.policy],
                    ].map(([k, v]) => (
                      <div key={k}>
                        <dt>{k}</dt>
                        <dd>
                          <code>{v}</code>
                        </dd>
                      </div>
                    ))}
                    {current.amount !== null && (
                      <div>
                        <dt>Amount</dt>
                        <dd>ZMW {current.amount.toFixed(2)}</dd>
                      </div>
                    )}
                  </dl>
                  <button
                    onClick={() => navigate("Audit trail", current.identity_id)}
                  >
                    View identity history
                    <ArrowRight />
                  </button>
                  {current.run_id && (
                    <button
                      disabled={busy}
                      onClick={() => exportRun(current.run_id)}
                    >
                      <Download />
                      Export run metrics
                    </button>
                  )}
                </div>
              </section>
            )}
          </div>
        )}
      </main>
      <dialog ref={dialog} aria-label="Analyst access">
        <form
          onSubmit={(e) => {
            e.preventDefault();
            const key = String(
              new FormData(e.currentTarget).get("token"),
            ).trim();
            e.currentTarget.reset();
            dialog.current?.close();
            void mutate(pending, key);
          }}
        >
          <div className="line">
            <h2>Analyst access</h2>
            <button
              aria-label="Cancel"
              type="button"
              onClick={() => {
                dialog.current?.querySelector("form")?.reset();
                dialog.current?.close();
              }}
            >
              <X />
            </button>
          </div>
          <p>
            Enter the analyst token to {task}. It is in{" "}
            <code>data/analyst.token</code> next to the server, unless you set{" "}
            <code>WHITE_CELL_TOKEN</code>. You stay unlocked until you select
            Lock or reload this page.
          </p>
          <label>
            Analyst token
            <input
              type="password"
              name="token"
              required
              autoFocus
              autoComplete="off"
            />
          </label>
          <button className="primary">
            Unlock
            <ArrowRight />
          </button>
        </form>
      </dialog>
    </>
  );
}
createRoot(document.getElementById("root")!).render(<App />);
