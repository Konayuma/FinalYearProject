package gateway

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
	"whitecell/internal/engine"
	"whitecell/internal/mock"
	"whitecell/internal/model"
)

type Outcome struct {
	Verified bool        `json:"verified"`
	Checks   mock.Checks `json:"checks"`
	Applied  bool        `json:"applied"`
}
type Response struct {
	Event string `json:"event_id"`
	ID    string `json:"decision_id"`
	engine.Result
	Action *Outcome `json:"action,omitempty"`
	Served bool     `json:"served"`
}

var duplicate = errors.New("duplicate event_id")

func (a *App) facts(tx *sql.Tx, e model.Event) (engine.Facts, error) {
	p := a.policy
	t, _ := time.Parse(time.RFC3339Nano, e.Timestamp)
	f := engine.Facts{Time: t, Transfer: !e.Login(), Failure: e.Type == "login_failure"}
	if e.Amount != nil {
		f.Amount = *e.Amount
	}
	var knownDevice, knownPayee bool
	err := tx.QueryRow(`SELECT
 count(*) FILTER(WHERE event_type='login_failure' AND timestamp>=?),
 count(*) FILTER(WHERE event_type IN ('transaction','transfer') AND timestamp>=?),
 count(*) FILTER(WHERE device_id=?)>0,
 count(*) FILTER(WHERE counterparty_id=? AND event_type IN ('transaction','transfer'))>0
 FROM events WHERE identity_id=? AND timestamp<=?`,
		stamp(t.Add(-time.Duration(p.FailureMinutes)*time.Minute)), stamp(t.Add(-time.Duration(p.TransferMinutes)*time.Minute)), e.Device, e.Payee, e.Identity, stamp(t)).Scan(&f.Failures, &f.Transfers, &knownDevice, &knownPayee)
	if err != nil {
		return f, err
	}
	if f.Failure {
		f.Failures++
	}
	if f.Transfer {
		f.Transfers++
	}
	f.NewDevice = e.Device != "" && e.Device != p.Baseline.Device && !knownDevice
	f.NewPayee = e.Payee != p.Baseline.Payee && !knownPayee
	err = tx.QueryRow("SELECT status='restricted' FROM identities WHERE identity_id=?", e.Identity).Scan(&f.Restricted)
	// If storage failed after apply, honour the existing mock restriction too.
	f.Restricted = f.Restricted || !a.service.Serve(e.Identity, "allow")
	return f, err
}
func incident(tx *sql.Tx, l link, priority string) error {
	id := "i-" + l.Event
	_, err := tx.Exec("INSERT INTO incidents VALUES(?,?,'open',?,?)", id, l.decision(), now(), priority)
	if err != nil {
		return err
	}
	return audit(tx, l, "gateway", "incident", id, priority+" priority · open")
}
func (a *App) process(e model.Event, received time.Time) (Response, error) {
	l := link{e.ID, e.Identity}
	r := Response{Event: e.ID, ID: l.decision()}
	err := a.write(func(tx *sql.Tx) error {
		var exists bool
		if err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM events WHERE event_id=?)", e.ID).Scan(&exists); err != nil {
			return err
		}
		if exists {
			return duplicate
		}
		if _, err := tx.Exec("INSERT OR IGNORE INTO identities VALUES(?,'active',?)", e.Identity, now()); err != nil {
			return err
		}
		facts, err := a.facts(tx, e)
		if err != nil {
			return err
		}
		_, err = tx.Exec("INSERT INTO events VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)", e.ID, stamp(facts.Time), e.Type, e.Identity, e.IP, e.Device, e.Amount, e.Currency, encode(e.Attributes), e.Label, e.Channel, e.Payee, e.Run, stamp(received))
		if err != nil {
			return err
		}
		r.Result = a.policy.Evaluate(facts)
		_, err = tx.Exec("INSERT INTO decisions VALUES(?,?,?,?,?,?,?,?)", r.ID, e.ID, r.Score, r.Decision, encode(r.Rules), r.Reason, nil, r.Version)
		if err != nil {
			return err
		}
		if err = audit(tx, l, "engine", "decision", r.ID, r.Reason+" · "+r.Version); err != nil {
			return err
		}
		if r.Decision == "flag" {
			return incident(tx, l, "normal")
		}
		return nil
	})
	if err != nil {
		return r, err
	}
	// Stamp the completion of the durable decision commit, before probes.
	// An interrupted measurement remains NULL and invalidates that benchmark.
	_, timingErr := a.db.Exec("UPDATE decisions SET decided_at=? WHERE decision_id=? AND decided_at IS NULL", now(), r.ID)
	if r.Decision == "block" {
		r.Action, err = a.defend(l)
	}
	r.Served = a.service.Serve(e.Identity, r.Decision)
	return r, errors.Join(err, timingErr)
}

// Bound even a non-cooperative adapter. Late responses cannot mark a timed-out action verified.
func (a *App) invoke(id string) (Outcome, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	type result struct {
		o   Outcome
		err error
	}
	ch := make(chan result, 1)
	go func() {
		applyErr := a.adapter.Apply(ctx, id)
		checks, verifyErr := a.adapter.Verify(ctx, id)
		err := errors.Join(applyErr, verifyErr)
		ch <- result{Outcome{err == nil && checks.Denied && checks.Served, checks, applyErr == nil}, err}
	}()
	select {
	case r := <-ch:
		return r.o, r.err
	case <-ctx.Done():
		return Outcome{}, ctx.Err()
	}
}
func (a *App) defend(l link) (*Outcome, error) {
	o, adapterErr := a.invoke(l.Identity)
	err := a.write(func(tx *sql.Tx) error {
		state := "failed"
		if o.Applied {
			state = "applied"
			if _, err := tx.Exec("UPDATE identities SET status='restricted' WHERE identity_id=?", l.Identity); err != nil {
				return err
			}
		}
		for _, kind := range []string{"block_request", "restrict_identity"} {
			id := kind + "-" + l.Event
			_, err := tx.Exec("INSERT INTO actions VALUES(?,?,?,?,?,?,?)", id, l.decision(), kind, state, o.Verified, now(), encode(o.Checks))
			if err != nil {
				return err
			}
			if err = audit(tx, l, "coordinator", "action", id, fmt.Sprintf("%s · verified=%t", state, o.Verified)); err != nil {
				return err
			}
		}
		for _, probe := range []string{fmt.Sprintf("target denied=%t", o.Checks.Denied), fmt.Sprintf("control served=%t", o.Checks.Served)} {
			if err := audit(tx, l, "mock", "probe", "block_request-"+l.Event, probe); err != nil {
				return err
			}
		}
		if !o.Verified {
			return incident(tx, l, "high")
		}
		return nil
	})
	return &o, errors.Join(err, adapterErr)
}
