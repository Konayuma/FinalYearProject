package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
	"whitecell/internal/mock"
	"whitecell/internal/model"
	"whitecell/internal/scenario"
)

const policyPath = "../../config/policy.json"
const testToken = "only-in-test-fixtures"

func openTest(t *testing.T, path string) *App {
	t.Helper()
	a, err := Open(path, policyPath, testToken)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { a.Close() })
	return a
}
func fresh(t *testing.T) *App { return openTest(t, t.TempDir()+"/test.sqlite") }
func request(t *testing.T, a *App, method, path, body string, status int, auth bool) []byte {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if auth {
		r.Header.Set("Authorization", "Bearer "+testToken)
	}
	w := httptest.NewRecorder()
	a.Handler(nil).ServeHTTP(w, r)
	if w.Code != status {
		t.Fatalf("%s got %d expected %d: %s", path, w.Code, status, w.Body)
	}
	return w.Body.Bytes()
}
func send(t *testing.T, a *App, e model.Event) Response {
	t.Helper()
	var r Response
	path := "/mock/wallet"
	if e.Login() {
		path = "/mock/login"
	}
	if err := json.Unmarshal(request(t, a, "POST", path, encode(e), 200, false), &r); err != nil {
		t.Fatal(err)
	}
	return r
}
func TestA1Intake(t *testing.T) {
	a := fresh(t)
	for _, bad := range []string{"{", "{}", "null", `{"event_id":42}`} {
		request(t, a, "POST", "/events", bad, 400, false)
	}
	for _, tc := range []struct {
		name string
		code int
	}{{"login", 200}, {"wallet", 200}, {"invalid", 400}, {"duplicate", 409}} {
		b, err := os.ReadFile("../../fixtures/" + tc.name + ".json")
		if err != nil {
			t.Fatal(err)
		}
		request(t, a, "POST", "/events", string(b), tc.code, false)
	}
	rows, err := a.list()
	if err != nil || len(rows) != 2 || rows[0].Score != 45 || rows[1].Score != 0 {
		t.Fatal(rows, err)
	}
	logs, err := a.history("", "rejection", "", "")
	if err != nil || len(logs) != 6 {
		t.Fatal(err, len(logs))
	}
	e := scenario.Suite("s", 42, 0)[0]
	e.Timestamp = "not-a-date"
	request(t, a, "POST", "/events", encode(e), 400, false)
	e.Timestamp = now()
	e.Label = "unknown"
	send(t, a, e)
	request(t, a, "GET", "/api/report?run_id=s", "", 422, false)
	m, err := a.report("s")
	if err != nil || m.DetectionRate != nil || m.Availability != nil || m.ContainmentSuccess != nil || m.Unclassified != 1 {
		t.Fatal(m, err)
	}
}
func TestA2LabelIndependenceAndContainment(t *testing.T) {
	a, b := fresh(t), fresh(t)
	for i, e := range scenario.Suite("s", 42, 0) {
		r := send(t, a, e)
		e.Label = "gift"
		other := send(t, b, e)
		if encode(r) != encode(other) {
			t.Fatal("label affected decision")
		}
		if i == 6 && (r.Score != 50 || r.Decision != "flag" || !r.Served) {
			t.Fatal(r)
		}
		if i == 10 && (r.Score != 70 || r.Served || r.Action == nil || !r.Action.Verified) {
			t.Fatal(r)
		}
		if i == 11 && (r.Score != 100 || r.Served) {
			t.Fatal(r)
		}
	}
	if a.service.Serve("user-s-000", "allow") || !a.service.Serve(mock.Control, "allow") {
		t.Fatal("incorrect mock access")
	}
	seal, err := a.verify()
	if err != nil || seal.Count == 0 {
		t.Fatal(err)
	}
	path := a.path
	a.Close()
	restarted := openTest(t, path)
	if restarted.service.Serve("user-s-000", "allow") {
		t.Fatal("lost restriction")
	}
}
func TestHistoryWindows(t *testing.T) {
	for _, tc := range []struct{ start, end, seconds, want int }{{2, 7, 300, 50}, {2, 7, 301, 15}, {7, 11, 120, 70}, {7, 11, 121, 45}} {
		a := fresh(t)
		suite := scenario.Suite("bounds", 42, 0)[tc.start:tc.end]
		last := &suite[len(suite)-1]
		ts, _ := time.Parse(time.RFC3339, suite[0].Timestamp)
		last.Timestamp = stamp(ts.Add(time.Duration(tc.seconds) * time.Second))
		var r Response
		for _, e := range suite {
			r = send(t, a, e)
		}
		if r.Score != tc.want {
			t.Fatal(tc, r)
		}
		isolated := *last
		isolated.ID = "other"
		isolated.Identity = "another"
		if send(t, a, isolated).Score != map[bool]int{true: 15, false: 45}[last.Login()] {
			t.Fatal("history leaked")
		}
	}
}

type substitute struct {
	a         *App
	mode      string
	persisted bool
}

func (s *substitute) Apply(ctx context.Context, id string) error {
	var n int
	err := s.a.db.QueryRow("SELECT count(*) FROM decisions WHERE decision='block'").Scan(&n)
	s.persisted = n == 1
	if s.mode == "timeout" {
		<-ctx.Done()
		return ctx.Err()
	}
	return err
}
func (s *substitute) Verify(ctx context.Context, id string) (mock.Checks, error) {
	return mock.Checks{Denied: s.mode != "target", Served: s.mode != "control"}, ctx.Err()
}
func TestA3Escalation(t *testing.T) {
	for _, mode := range []string{"target", "control", "timeout"} {
		t.Run(mode, func(t *testing.T) {
			a := fresh(t)
			s := &substitute{a: a, mode: mode}
			a.adapter = s
			for i, e := range scenario.Suite("probe", 42, 0)[:11] {
				if i == 10 && mode == "timeout" {
					request(t, a, "POST", "/events", encode(e), 503, false)
				} else {
					send(t, a, e)
				}
			}
			rows, err := a.list()
			if err != nil {
				t.Fatal(err)
			}
			r := rows[0]
			if r.Priority != "high" || r.Status != "open" || r.Action == nil || r.Action.Verified || mode != "timeout" && !s.persisted {
				t.Fatal(r)
			}
			logs, err := a.history("", "probe", "", "")
			if err != nil || len(logs) != 2 {
				t.Fatal(err)
			}
			if _, err = a.verify(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
func TestOutageRecovery(t *testing.T) {
	a := fresh(t)
	a.Close()
	request(t, a, "POST", "/events", encode(scenario.Suite("down", 1, 0)[0]), 503, false)
	b := openTest(t, a.path)
	logs, err := b.history("", "recovery", "", "")
	if err != nil || len(logs) != 1 {
		t.Fatal(err)
	}
	if _, err = b.db.Exec("CREATE TRIGGER fail_action BEFORE INSERT ON actions BEGIN SELECT RAISE(ABORT,'fault'); END"); err != nil {
		t.Fatal(err)
	}
	for i, e := range scenario.Suite("partial", 1, 0)[:11] {
		if i == 10 {
			request(t, b, "POST", "/events", encode(e), 503, false)
		} else {
			send(t, b, e)
		}
	}
	request(t, b, "GET", "/api/report?run_id=partial", "", 422, false)
	if _, err = b.db.Exec("DROP TRIGGER fail_action"); err != nil {
		t.Fatal(err)
	}
	b.Close()
	c := openTest(t, b.path)
	m, err := c.report("partial")
	if err != nil || m.MissingActions != 0 || m.Verified != 1 || m.Total != 11 {
		t.Fatal(m, err)
	}
}
func TestA4AccessAndHistory(t *testing.T) {
	a := fresh(t)
	request(t, a, "POST", "/api/demo", "{}", 401, false)
	request(t, a, "POST", "/events", strings.Repeat("x", maxBody+1), 413, false)
	r := httptest.NewRequest("GET", "/api/events", nil)
	r.Header.Set("Origin", "https://other.invalid")
	w := httptest.NewRecorder()
	a.Handler(nil).ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
	start := now()
	for _, e := range scenario.Suite("review", 42, 0) {
		send(t, a, e)
	}
	path := "/api/incidents/i-review-000-07"
	request(t, a, "PATCH", path, `{"status":"reviewed"}`, 401, false)
	request(t, a, "PATCH", path, `{"status":"closed"}`, 409, true)
	request(t, a, "PATCH", path, `{"status":"reviewed"}`, 200, true)
	request(t, a, "PATCH", path, `{"status":"closed"}`, 200, true)
	logs, err := a.history("user-review-000", "incident", start, now())
	if err != nil || len(logs) != 3 || logs[0].Actor != "analyst" {
		t.Fatal(logs, err)
	}
	request(t, a, "GET", "/api/integrity", "", 200, false)
	for _, q := range []string{"UPDATE events SET amount=0", "DELETE FROM events", "UPDATE audit_log SET detail='x'", "DELETE FROM audit_log"} {
		if _, err = a.db.Exec(q); err == nil {
			t.Fatal("mutable evidence")
		}
	}
}
func TestA4Tamper(t *testing.T) {
	for _, tail := range []bool{false, true} {
		a := fresh(t)
		send(t, a, scenario.Suite("tamper", 42, 0)[0])
		saved, err := a.verify()
		if err != nil {
			t.Fatal(err)
		}
		q := "DROP TRIGGER freeze_log; UPDATE audit_log SET detail='altered'"
		if tail {
			q = "DROP TRIGGER retain_log; DELETE FROM audit_log WHERE audit_id=(SELECT max(audit_id) FROM audit_log)"
		}
		if _, err = a.db.Exec(q); err != nil {
			t.Fatal(err)
		}
		current, err := a.verify()
		if !tail && err == nil || tail && current == saved {
			t.Fatal("tamper undetected")
		}
	}
}
func TestA5Concurrent(t *testing.T) {
	a := fresh(t)
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for _, e := range scenario.Suite("mix", 42, i) {
				w := httptest.NewRecorder()
				a.Handler(nil).ServeHTTP(w, httptest.NewRequest("POST", "/events", strings.NewReader(encode(e))))
				if w.Code != 200 {
					t.Error(fmt.Sprint(w.Code, w.Body))
					return
				}
			}
		}(i)
	}
	wg.Wait()
	m, err := a.report("mix")
	if err != nil || m.Total != 52 || m.Detected != 12 || m.FalsePositives != 4 || m.Verified != 8 || m.AllowedLegitimate != 20 || *m.DetectionRate != 3.0/7 || *m.FalsePositiveRate != 1.0/6 || *m.ContainmentSuccess != 1 || *m.Availability != 5.0/6 || *m.MeanLatencyMS <= 0 {
		t.Fatal(m, err)
	}
}
