package gateway

import (
	"context"
	"crypto/sha256"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	_ "modernc.org/sqlite"
	"os"
	"strings"
	"sync"
	"time"
	"whitecell/internal/engine"
	"whitecell/internal/mock"
)

//go:embed schema.sql
var schema string

const layout = "2006-01-02T15:04:05.000000000Z"

func stamp(t time.Time) string { return t.UTC().Format(layout) }
func now() string              { return stamp(time.Now()) }
func encode(x any) string {
	b, err := json.Marshal(x)
	if err != nil {
		panic(err)
	}
	return string(b)
}

type App struct {
	db          *sql.DB
	mu          sync.Mutex // one writer, including decision → enforcement ordering
	policy      engine.Policy
	service     *mock.Service
	adapter     mock.Adapter
	token, path string
}

func (a *App) Close() error { return a.db.Close() }
func Open(path, policyPath, token string) (*App, error) {
	return WithMock(path, policyPath, token, mock.New(""))
}
func WithMock(path, policyPath, token string, s *mock.Service) (*App, error) {
	p, err := engine.Load(policyPath)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(3000)&_pragma=journal_mode(WAL)&_pragma=synchronous(FULL)&_pragma=recursive_triggers(1)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)

	a := &App{db: db, path: path, policy: p, service: s, adapter: s, token: token}
	if err = a.init(); err != nil {
		db.Close()
		return nil, err
	}
	return a, nil
}
func (a *App) init() error {
	if _, err := a.db.Exec(schema); err != nil {
		return err
	}
	if _, err := a.verify(); err != nil {
		return err
	}
	if err := a.recoverLog(); err != nil {
		return err
	}
	rows, err := a.db.Query("SELECT identity_id FROM identities WHERE status='restricted'")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			return err
		}
		if err = a.service.Apply(context.Background(), id); err != nil {
			return err
		}
	}
	if err = rows.Err(); err != nil {
		return err
	}
	// A process may have stopped after persisting a block, before recording its result.
	pending, err := a.db.Query(`SELECT event_id,identity_id FROM events JOIN decisions USING(event_id)
 WHERE decision='block' AND NOT EXISTS(SELECT 1 FROM actions WHERE actions.decision_id=decisions.decision_id)`)
	if err != nil {
		return err
	}
	defer pending.Close()
	var work []link
	for pending.Next() {
		var l link
		if err = pending.Scan(&l.Event, &l.Identity); err != nil {
			return err
		}
		work = append(work, l)
	}
	if err = pending.Err(); err != nil {
		return err
	}
	for _, l := range work {
		if _, err = a.defend(l); err != nil {
			return err
		}
	}
	return nil
}

type link struct{ Event, Identity string }

func (l link) decision() string {
	if l.Event == "" {
		return ""
	}
	return "d-" + l.Event
}
func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

type Audit struct {
	ID       int64  `json:"audit_id"`
	At       string `json:"occurred_at"`
	Actor    string `json:"actor"`
	Type     string `json:"entity_type"`
	Entity   string `json:"entity_id"`
	Detail   string `json:"detail"`
	Identity string `json:"identity_id"`
	Event    string `json:"event_id"`
	Decision string `json:"decision_id"`
	Prev     string `json:"prev_hash"`
	Hash     string `json:"entry_hash"`
}

func (r Audit) digest() string {
	payload := encode([]any{r.ID, r.At, r.Actor, r.Type, r.Entity, r.Detail, r.Identity, r.Event, r.Decision})
	return fmt.Sprintf("%x", sha256.Sum256([]byte(payload+r.Prev)))
}

const columns = `audit_id,occurred_at,actor,entity_type,entity_id,detail,identity_id,COALESCE(event_id,''),COALESCE(decision_id,''),prev_hash,entry_hash`

func (r *Audit) scan(rows *sql.Rows) error {
	return rows.Scan(&r.ID, &r.At, &r.Actor, &r.Type, &r.Entity, &r.Detail, &r.Identity, &r.Event, &r.Decision, &r.Prev, &r.Hash)
}
func audit(tx *sql.Tx, l link, actor, kind, id, detail string) error {
	r := Audit{At: now(), Actor: actor, Type: kind, Entity: id, Detail: detail, Identity: l.Identity, Event: l.Event, Decision: l.decision()}
	err := tx.QueryRow("SELECT audit_id,entry_hash FROM audit_log ORDER BY audit_id DESC LIMIT 1").Scan(&r.ID, &r.Prev)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	r.ID++
	_, err = tx.Exec("INSERT INTO audit_log VALUES(?,?,?,?,?,?,?,?,?,?,?)", r.ID, r.At, r.Actor, r.Type, r.Entity, r.Detail, r.Prev, r.digest(), r.Identity, nullable(r.Event), nullable(r.Decision))
	return err
}

type Seal struct {
	Count int64  `json:"count"`
	Head  string `json:"head"`
}

func (a *App) verify() (Seal, error) {
	var s Seal
	rows, err := a.db.Query("SELECT " + columns + " FROM audit_log ORDER BY audit_id")
	if err != nil {
		return s, err
	}
	defer rows.Close()
	for rows.Next() {
		var r Audit
		if err = r.scan(rows); err != nil {
			return s, err
		}
		if r.ID != s.Count+1 || r.Prev != s.Head || r.digest() != r.Hash {
			return s, fmt.Errorf("broken audit chain at %d", r.ID)
		}
		s = Seal{r.ID, r.Hash}
	}
	if err = rows.Err(); err != nil {
		return s, err
	}
	var failures int
	err = a.db.QueryRow(`SELECT (SELECT count(*) FROM pragma_foreign_key_check) +
 (SELECT count(*) FROM (SELECT action_id AS id,decision_id FROM actions UNION ALL SELECT incident_id,decision_id FROM incidents) x
 JOIN decisions d USING(decision_id) WHERE NOT EXISTS
 (SELECT 1 FROM audit_log a WHERE a.entity_id=x.id AND a.event_id=d.event_id AND a.decision_id=x.decision_id))`).Scan(&failures)
	if err != nil {
		return s, err
	}
	if failures > 0 {
		return s, fmt.Errorf("missing relational evidence")
	}
	return s, nil
}
func (a *App) write(fn func(*sql.Tx) error) error {
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}
func (a *App) diagnostic(id string, cause error) {
	msg := encode(map[string]string{"event_id": id, "at": now(), "error": cause.Error()})
	log.Print(msg)
	if a.write(func(tx *sql.Tx) error { return audit(tx, link{}, "gateway", "failure", id, msg) }) == nil {
		return
	}
	f, err := os.OpenFile(a.path+".recovery", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err == nil {
		defer f.Close()
		if _, err = f.WriteString(msg + "\n"); err == nil {
			err = f.Sync()
		}
	}
	if err != nil {
		log.Print("diagnostic storage unavailable: ", err)
	}
}
func (a *App) recoverLog() error {
	path := a.path + ".recovery"
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	err = a.write(func(tx *sql.Tx) error {
		for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
			if err := audit(tx, link{}, "gateway", "recovery", "storage", line); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	return os.Remove(path)
}
