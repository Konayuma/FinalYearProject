// Package scenario defines the frozen synthetic evaluation manifest.
package scenario

import (
	"fmt"
	"math/rand"
	"time"
	"whitecell/internal/model"
)

const Version = "mixed-v1"

var Malicious = map[string]bool{"routine": false, "travel": false, "purchase": false, "gift": false, "repeated_failure": true, "velocity": true, "restricted_retry": true}

func Suite(run string, seed int64, stream int) []model.Event {
	rng := rand.New(rand.NewSource(seed + int64(stream)))
	prefix := fmt.Sprintf("%s-%03d", run, stream)
	t := time.Date(2026, 1, 20, 9, rng.Intn(60), 0, 0, time.UTC)
	var suite []model.Event
	add := func(kind, label, device, payee string, amount float64) {
		e := model.Event{ID: fmt.Sprintf("%s-%02d", prefix, len(suite)+1), Timestamp: t.Format(time.RFC3339), Identity: "user-" + prefix, Run: run, Type: kind, Label: label, Device: device, IP: fmt.Sprintf("203.0.113.%d", 1+rng.Intn(250)), Currency: "ZMW", Channel: "mobile_app", Payee: payee}
		if payee != "" {
			e.Amount = &amount
		}
		if label == "gift" {
			e.Identity += "-gift"
		}
		suite = append(suite, e)
		t = t.Add(10 * time.Second)
	}
	add("login_success", "routine", "dev-known", "", 0)
	add("login_success", "travel", "dev-travel", "", 0)
	for i := 0; i < 5; i++ {
		d := "dev-known"
		if i == 4 {
			d = "dev-new"
		}
		add("login_failure", "repeated_failure", d, "", 0)
	}
	for i := 0; i < 3; i++ {
		add("transfer", "purchase", "dev-known", "payee-known", float64(50+rng.Intn(50)))
	}
	add("transfer", "velocity", "dev-known", "payee-new", 1200)
	add("login_success", "restricted_retry", "dev-known", "", 0)
	add("transfer", "gift", "dev-known", "payee-gift", 1500)
	return suite
}
