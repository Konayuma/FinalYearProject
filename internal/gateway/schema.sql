CREATE TABLE IF NOT EXISTS identities(identity_id TEXT PRIMARY KEY,status TEXT NOT NULL CHECK(status IN ('active','restricted')),created_at TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS events(
 event_id TEXT PRIMARY KEY,timestamp TEXT NOT NULL,event_type TEXT NOT NULL,
 identity_id TEXT REFERENCES identities,source_ip TEXT,device_id TEXT,amount REAL,currency TEXT,
 attributes_json TEXT,scenario_label TEXT,channel TEXT,counterparty_id TEXT,run_id TEXT,received_at TEXT NOT NULL);
CREATE INDEX IF NOT EXISTS history ON events(identity_id,timestamp);
CREATE INDEX IF NOT EXISTS runs ON events(run_id);
CREATE TABLE IF NOT EXISTS decisions(
 decision_id TEXT PRIMARY KEY,event_id TEXT UNIQUE REFERENCES events,risk_score INTEGER CHECK(risk_score BETWEEN 0 AND 100),
 decision TEXT CHECK(decision IN ('allow','flag','block')),triggered_rules TEXT,reason TEXT,decided_at TEXT,policy TEXT);
CREATE TABLE IF NOT EXISTS actions(
 action_id TEXT PRIMARY KEY,decision_id TEXT REFERENCES decisions,action_type TEXT CHECK(action_type IN ('block_request','restrict_identity')),
 outcome TEXT CHECK(outcome IN ('applied','failed')),verified INTEGER CHECK(verified IN (0,1)),executed_at TEXT,checks TEXT);
CREATE TABLE IF NOT EXISTS incidents(
 incident_id TEXT PRIMARY KEY,decision_id TEXT REFERENCES decisions,status TEXT CHECK(status IN ('open','reviewed','closed')),opened_at TEXT,priority TEXT);
CREATE TABLE IF NOT EXISTS audit_log(
 audit_id INTEGER PRIMARY KEY,occurred_at TEXT,actor TEXT,entity_type TEXT,entity_id TEXT,detail TEXT,
 prev_hash TEXT,entry_hash TEXT,identity_id TEXT,event_id TEXT REFERENCES events,decision_id TEXT REFERENCES decisions);
CREATE INDEX IF NOT EXISTS audit_identity ON audit_log(identity_id);
CREATE TRIGGER IF NOT EXISTS freeze_events BEFORE UPDATE ON events BEGIN SELECT RAISE(ABORT,'immutable'); END;
CREATE TRIGGER IF NOT EXISTS retain_events BEFORE DELETE ON events BEGIN SELECT RAISE(ABORT,'immutable'); END;
CREATE TRIGGER IF NOT EXISTS freeze_log BEFORE UPDATE ON audit_log BEGIN SELECT RAISE(ABORT,'immutable'); END;
CREATE TRIGGER IF NOT EXISTS retain_log BEFORE DELETE ON audit_log BEGIN SELECT RAISE(ABORT,'immutable'); END;
PRAGMA user_version=1;
