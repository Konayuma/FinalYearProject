package engine

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestBoundaries(t *testing.T) {
	p, err := Load("../../config/policy.json")
	if err != nil {
		t.Fatal(err)
	}
	for n, want := range map[int]string{0: "allow", 39: "allow", 40: "flag", 69: "flag", 70: "block", 100: "block"} {
		if p.Decide(n) != want {
			t.Error(n)
		}
	}
	f := Facts{Time: time.Date(2026, 1, 1, 6, 0, 0, 0, time.UTC)}
	check := func(want int) {
		t.Helper()
		if r := p.Evaluate(f); r.Score != want {
			t.Fatalf("want %d, got %+v", want, r)
		}
	}
	check(0)
	f.Time = f.Time.Add(-time.Second)
	check(10)
	f.NewDevice = true
	check(25)
	f.Failure = true
	f.Failures = 4
	check(25)
	f.Failures++
	check(60)
	f = Facts{Transfer: true, Amount: 300, Transfers: 3, NewPayee: true}
	check(0)
	f.Amount = 300.01
	check(25)
	f.Amount = 999
	check(25)
	f.Amount = 1000
	check(45)
	f.NewPayee = false
	check(25)
	f.NewPayee = true
	f.Transfers++
	check(70)
	f.Restricted = true
	check(100)
}
func TestConfig(t *testing.T) {
	b, err := os.ReadFile("../../config/policy.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range []string{"41", "-1", "1000"} {
		path := t.TempDir() + "/rules.json"
		if err = os.WriteFile(path, []byte(strings.Replace(string(b), "35", v, 1)), 0600); err != nil {
			t.Fatal(err)
		}
		p, err := Load(path)
		if v != "41" {
			if err == nil {
				t.Fatal("invalid accepted")
			}
			continue
		}
		if err != nil || p.Evaluate(Facts{Failure: true, Failures: 5, Time: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}).Decision != "flag" {
			t.Fatal(err)
		}
	}
}
