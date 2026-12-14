package model

import (
	"encoding/json"
	"fmt"
	"net/netip"
	"regexp"
	"strings"
	"time"
)

type Event struct {
	ID         string                     `json:"event_id"`
	Timestamp  string                     `json:"timestamp"`
	Type       string                     `json:"event_type"`
	Identity   string                     `json:"identity_id"`
	IP         string                     `json:"source_ip"`
	Device     string                     `json:"device_id"`
	Channel    string                     `json:"channel"`
	Amount     *float64                   `json:"amount"`
	Currency   string                     `json:"currency"`
	Payee      string                     `json:"counterparty_id"`
	Attributes map[string]json.RawMessage `json:"attributes"`
	Label      string                     `json:"scenario_label"`
	Run        string                     `json:"run_id"`
}

var ID = regexp.MustCompile("^[a-zA-Z0-9_-]{1,80}$")
var synthetic = netip.MustParsePrefix("203.0.113.0/24")

func (e Event) Validate() error {
	if !ID.MatchString(e.ID) || !ID.MatchString(e.Identity) || e.Identity == "control" {
		return fmt.Errorf("invalid event or identity ID")
	}
	for _, s := range []string{e.Run, e.Device, e.Payee, e.Label, e.Channel} {
		if s != "" && !ID.MatchString(s) {
			return fmt.Errorf("invalid identifier")
		}
	}
	if t, err := time.Parse(time.RFC3339Nano, e.Timestamp); err != nil || t.Year() < 1971 || t.Year() > 2200 {
		return fmt.Errorf("invalid timestamp")
	}
	if e.IP != "" {
		ip, err := netip.ParseAddr(e.IP)
		if err != nil || !synthetic.Contains(ip) {
			return fmt.Errorf("use a synthetic 203.0.113.x address")
		}
	}
	if e.Currency != "" && e.Currency != "ZMW" || e.Amount != nil && *e.Amount < 0 {
		return fmt.Errorf("expected nonnegative ZMW amount")
	}
	if e.Type == "transaction" || e.Type == "transfer" {
		if e.Amount == nil || e.Payee == "" {
			return fmt.Errorf("transfer needs amount and counterparty_id")
		}
	} else if e.Type != "login_failure" && e.Type != "login_success" {
		return fmt.Errorf("invalid event_type")
	}
	return nil
}
func (e Event) Login() bool { return strings.HasPrefix(e.Type, "login_") }
