import { useState } from "react";
import {
  ArrowRight,
  Check,
  Play,
  ShieldCheck,
  ShieldAlert,
  ShieldBan,
  Terminal,
  LockKeyhole,
} from "lucide-react";

const examples = [
  {
    name: "Allowed",
    icon: ShieldCheck,
    score: 0,
    event: "Routine login",
    factors: ["Known device", "Normal hours"],
    result: "The request proceeds. No incident opens.",
    tone: "allow",
  },
  {
    name: "Flagged",
    icon: ShieldAlert,
    score: 50,
    event: "Fifth failed login",
    factors: ["Repeated failures +35", "New device +15"],
    result:
      "The request passes the risk check, but an analyst must review the login attempts.",
    tone: "flag",
  },
  {
    name: "Blocked",
    icon: ShieldBan,
    score: 70,
    event: "ZMW 1,200 transfer",
    factors: [
      "Unusual amount +25",
      "Rapid transfers +25",
      "New payee, high value +20",
    ],
    result:
      "White Cell denies the transfer and checks that the restriction works while another user still has access.",
    tone: "block",
  },
] as const;

export function Guide({
  run,
  disabled,
  unlocked,
}: {
  run: () => void;
  disabled: boolean;
  unlocked: boolean;
}) {
  const [index, choose] = useState(2);
  const example = examples[index];
  return (
    <div className="guide">
      <div className="intro">
        <div className="eyebrow">White Cell walkthrough</div>
        <h2>Follow a payment from request to decision</h2>
        <p>
          See how White Cell scores mobile money activity. Run 13 synthetic
          events, investigate a flagged login and check why a transfer was
          blocked.
        </p>
        <button className="primary" disabled={disabled} onClick={run}>
          <Play />
          Run demo
        </button>
        <small>
          <LockKeyhole />
          {unlocked
            ? "Analyst access active"
            : "Requires your local analyst token"}
        </small>
      </div>
      <div className="example">
        <div className="example-title">Example · Default policy</div>
        <div role="group" aria-label="Explore decisions">
          {examples.map(({ name, icon: Icon }, i) => (
            <button
              key={name}
              aria-pressed={i === index}
              onClick={() => choose(i)}
            >
              <Icon />
              {name}
            </button>
          ))}
        </div>
        <div aria-live="polite">
          <div className="diagram">
            <div>
              <h3>{example.event}</h3>
              {example.factors.map((f) => (
                <div key={f} className="factor">
                  {f}
                </div>
              ))}
            </div>
            <ArrowRight />
            <div className="dial">
              <svg viewBox="0 0 100 100" aria-hidden="true">
                <circle cx="50" cy="50" r="45" />
                <circle
                  className={example.tone}
                  cx="50"
                  cy="50"
                  r="45"
                  pathLength="100"
                  strokeDasharray={example.score + " 100"}
                />
              </svg>
              <b>{example.score}</b>
              <span>Risk / 100</span>
            </div>
          </div>
          <p>{example.result}</p>
          <div className="thresholds">
            Allow 0–39 · Flag 40–69 · Block 70–100
          </div>
        </div>
      </div>
      <div className="steps">
        <div>
          <span>01</span>
          <h3>Inspect a decision</h3>
          <p>Select an event to see which rules contributed to its score.</p>
        </div>
        <div>
          <span>02</span>
          <h3>Review an incident</h3>
          <p>Check the evidence, mark the incident reviewed, then close it.</p>
        </div>
        <div>
          <span>03</span>
          <h3>Check the audit trail</h3>
          <p>
            Open the identity history to verify each action and status change.
          </p>
        </div>
      </div>
      <details>
        <summary>
          <Terminal />
          Prefer the command line?
        </summary>
        <p>
          With the server on port 8080, run this from the project folder in
          another terminal. Choose a new run ID each time.
        </p>
        <code>./bin/simulator -run practice01 -streams 1</code>
      </details>
    </div>
  );
}

export function TokenHelp() {
  const [copied, setCopied] = useState(false);
  const [failed, setFailed] = useState(false);
  const ua = typeof navigator === "undefined" ? "" : navigator.userAgent;
  const [system, command] = /Windows/.test(ua)
    ? [
        "Windows, in PowerShell",
        "Get-Content data\\analyst.token | Set-Clipboard",
      ]
    : /Mac/.test(ua)
      ? ["macOS", "pbcopy < data/analyst.token"]
      : ["Linux with Wayland", "wl-copy --paste-once < data/analyst.token"];
  async function copy() {
    try {
      await navigator.clipboard.writeText(command);
      setCopied(true);
      setFailed(false);
    } catch {
      setFailed(true);
    }
  }
  return (
    <details
      className="token-help"
      onToggle={() => {
        setCopied(false);
        setFailed(false);
      }}
    >
      <summary>Where do I find my token?</summary>
      <p>
        Open <code>data/analyst.token</code> in the folder where you started the
        server. Copy the token privately. If you configured{" "}
        <code>WHITE_CELL_TOKEN</code>, use that value instead.
      </p>
      <p>
        On {system}, run this command from the project folder, then paste into
        the field above.
      </p>
      <code>{command}</code>
      <button type="button" onClick={copy}>
        {copied ? (
          <>
            <Check />
            Command copied
          </>
        ) : (
          "Copy command"
        )}
      </button>
      {failed && <p>Copy the command above manually.</p>}
    </details>
  );
}
