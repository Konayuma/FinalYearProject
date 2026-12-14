// Package engine deliberately accepts only facts, never evaluation labels.
package engine

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"
)

type Policy struct {
	Weights                          map[string]int
	Flag, Block, Failures, Transfers int
	FailureMinutes                   int `json:"failure_minutes"`
	TransferMinutes                  int `json:"transfer_minutes"`
	Multiple                         float64
	High                             float64 `json:"high_value"`
	Baseline                         struct {
		Device, Payee string
		Start, End    int
		Typical       float64
	}
	Version string `json:"-"`
}

func Load(path string) (Policy, error) {
	var p Policy
	raw, err := os.ReadFile(path)
	if err != nil {
		return p, err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err = dec.Decode(&p); err != nil {
		return p, err
	}
	b := p.Baseline
	if dec.Decode(new(any)) != io.EOF || len(p.Weights) != 7 || p.Flag < 1 || p.Block <= p.Flag || p.Block > 100 || p.Failures < 1 || p.Transfers < 1 || p.FailureMinutes < 1 || p.TransferMinutes < 1 || p.FailureMinutes > 1440 || p.TransferMinutes > 1440 || p.Multiple <= 0 || p.High <= 0 || b.Device == "" || b.Payee == "" || b.Start < 0 || b.End > 24 || b.Start >= b.End || b.Typical <= 0 {
		return p, fmt.Errorf("invalid policy or baseline")
	}
	for i := 1; i <= 7; i++ {
		w, ok := p.Weights[fmt.Sprintf("R%d", i)]
		if !ok || w < 0 || w > 100 {
			return p, fmt.Errorf("invalid R%d", i)
		}
	}
	if p.Weights["R7"] < p.Block {
		return p, fmt.Errorf("restricted identities must block")
	}
	p.Version = fmt.Sprintf("%x", sha256.Sum256(raw))
	return p, nil
}

type Facts struct {
	Time                                               time.Time
	Failure, Transfer, NewDevice, NewPayee, Restricted bool
	Failures, Transfers                                int // includes current attempt
	Amount                                             float64
}
type Match struct {
	ID     string `json:"id"`
	Points int    `json:"points"`
	Name   string `json:"name"`
}
type Result struct {
	Score    int     `json:"risk_score"`
	Decision string  `json:"decision"`
	Rules    []Match `json:"triggered_rules"`
	Reason   string  `json:"reason"`
	Version  string  `json:"policy"`
}

func (p Policy) Decide(score int) string {
	if score >= p.Block {
		return "block"
	}
	if score >= p.Flag {
		return "flag"
	}
	return "allow"
}
func (p Policy) Evaluate(f Facts) Result {
	r := Result{Rules: []Match{}, Version: p.Version}
	add := func(ok bool, id, name string) {
		if ok {
			w := p.Weights[id]
			r.Score = min(100, r.Score+w)
			r.Rules = append(r.Rules, Match{id, w, name})
		}
	}
	h := f.Time.UTC().Hour()
	add(f.Failure && f.Failures >= p.Failures, "R1", "Repeated failed logins")
	add(!f.Transfer && f.NewDevice, "R2", "Unfamiliar device")
	add(!f.Transfer && (h < p.Baseline.Start || h >= p.Baseline.End), "R3", "Outside normal hours")
	add(f.Transfer && f.Amount > p.Multiple*p.Baseline.Typical, "R4", "Above typical amount")
	add(f.Transfer && f.Transfers >= p.Transfers, "R5", "Rapid transfers")
	add(f.Transfer && f.NewPayee && f.Amount >= p.High, "R6", "High value to new payee")
	add(f.Restricted, "R7", "Restricted identity")
	r.Decision = p.Decide(r.Score)
	why := "No rules matched"
	if len(r.Rules) > 0 {
		why = r.Rules[0].Name
		for _, m := range r.Rules[1:] {
			why += ", " + m.Name
		}
	}
	r.Reason = fmt.Sprintf("%s. Score %d → %s (flag ≥ %d, block ≥ %d).", why, r.Score, r.Decision, p.Flag, p.Block)
	return r
}
