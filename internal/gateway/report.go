package gateway

import (
	"encoding/json"
	"fmt"
	"time"
	"whitecell/internal/scenario"
)

type Metrics struct {
	Run                                                                                                                       string `json:"run_id"`
	Total, Malicious, Legitimate, Detected, FalsePositives, AllowedLegitimate, Blocks, Verified, Unclassified, MissingActions int
	DetectionRate, FalsePositiveRate, ContainmentSuccess, Availability, MeanLatencyMS                                         *float64
	Policies                                                                                                                  map[string]int
	Decisions                                                                                                                 map[string]int
	Seal                                                                                                                      Seal
}

func ratio(n, d int) *float64 {
	if d == 0 {
		return nil
	}
	v := float64(n) / float64(d)
	return &v
}
func (a *App) report(run string) (Metrics, error) {
	m := Metrics{Run: run, Policies: map[string]int{}, Decisions: map[string]int{}}
	rows, err := a.db.Query(`SELECT scenario_label,decision,verified,received_at,decided_at,policy
 FROM events JOIN decisions USING(event_id) LEFT JOIN actions ON actions.decision_id=decisions.decision_id AND action_type='block_request' WHERE run_id=?`, run)
	if err != nil {
		return m, err
	}
	defer rows.Close()
	var latency time.Duration
	for rows.Next() {
		var label, d, start, end, version string
		var verified *bool
		if err = rows.Scan(&label, &d, &verified, &start, &end, &version); err != nil {
			return m, err
		}
		t, err := time.Parse(layout, start)
		if err != nil {
			return m, err
		}
		u, err := time.Parse(layout, end)
		if err != nil {
			return m, err
		}
		latency += u.Sub(t)
		m.Total++
		m.Policies[version]++
		m.Decisions[d]++
		if d == "block" {
			m.Blocks++
			if verified == nil {
				m.MissingActions++
			} else if *verified {
				m.Verified++
			}
		}
		malicious, ok := scenario.Malicious[label]
		if !ok {
			m.Unclassified++
			continue
		}
		if malicious {
			m.Malicious++
			if d != "allow" {
				m.Detected++
			}
		} else {
			m.Legitimate++
			if d == "allow" {
				m.AllowedLegitimate++
			} else {
				m.FalsePositives++
			}
		}
	}
	if err = rows.Err(); err != nil {
		return m, err
	}
	m.DetectionRate = ratio(m.Detected, m.Malicious)
	m.FalsePositiveRate = ratio(m.FalsePositives, m.Legitimate)
	m.ContainmentSuccess = ratio(m.Verified, m.Blocks)
	m.Availability = ratio(m.AllowedLegitimate, m.Legitimate)
	if m.Total > 0 {
		v := float64(latency) / float64(time.Millisecond) / float64(m.Total)
		m.MeanLatencyMS = &v
	}
	m.Seal, err = a.verify()
	return m, err
}

type Item struct {
	Response
	Timestamp string   `json:"timestamp"`
	Identity  string   `json:"identity_id"`
	Type      string   `json:"event_type"`
	Amount    *float64 `json:"amount"`
	Incident  string   `json:"incident_id"`
	Status    string   `json:"status"`
	Priority  string   `json:"priority"`
	Run       string   `json:"run_id"`
}

func (a *App) list() ([]Item, error) {
	rows, err := a.db.Query(`SELECT e.event_id,timestamp,identity_id,event_type,amount,run_id,d.decision_id,risk_score,decision,triggered_rules,reason,policy,
 coalesce(incident_id,''),coalesce(status,''),coalesce(priority,''),outcome,verified,checks
 FROM events e JOIN decisions d USING(event_id)
 LEFT JOIN incidents i USING(decision_id)
 LEFT JOIN actions a ON a.decision_id=d.decision_id AND action_type='block_request' ORDER BY e.rowid DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Item{}
	for rows.Next() {
		var i Item
		var rules string
		var state, checks *string
		var verified *bool
		if err = rows.Scan(&i.Event, &i.Timestamp, &i.Identity, &i.Type, &i.Amount, &i.Run, &i.ID, &i.Score, &i.Decision, &rules, &i.Reason, &i.Version, &i.Incident, &i.Status, &i.Priority, &state, &verified, &checks); err != nil {
			return nil, err
		}
		if err = json.Unmarshal([]byte(rules), &i.Rules); err != nil {
			return nil, err
		}
		i.Served = i.Decision != "block"
		if state != nil {
			if verified == nil || checks == nil {
				return nil, fmt.Errorf("incomplete action")
			}
			i.Action = &Outcome{Applied: *state == "applied", Verified: *verified}
			if err = json.Unmarshal([]byte(*checks), &i.Action.Checks); err != nil {
				return nil, err
			}
		}
		items = append(items, i)
	}
	return items, rows.Err()
}
func (a *App) history(id, kind, from, to string) ([]Audit, error) {
	rows, err := a.db.Query("SELECT "+columns+` FROM audit_log WHERE (?='' OR identity_id=?) AND (?='' OR entity_type=?) AND occurred_at>=? AND (?='' OR occurred_at<=?) ORDER BY audit_id DESC`, id, id, kind, kind, from, to, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	logs := []Audit{}
	for rows.Next() {
		var r Audit
		if err = r.scan(rows); err != nil {
			return nil, err
		}
		logs = append(logs, r)
	}
	return logs, rows.Err()
}
