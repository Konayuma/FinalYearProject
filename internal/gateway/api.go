package gateway

import (
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"strings"
	"time"
	"whitecell/internal/model"
	"whitecell/internal/scenario"
)

func reply(w http.ResponseWriter, status int, x any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(x)
}
func problem(w http.ResponseWriter, status int, s string) {
	reply(w, status, map[string]string{"error": s})
}
func decode(r *http.Request, v any) error {
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return err
	}
	if d.Decode(new(any)) != io.EOF {
		return errors.New("extra JSON")
	}
	return nil
}

const maxBody = 65536

func (a *App) Handler(dashboard fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/", New(dashboard))
	mux.HandleFunc("POST /events", a.intake)
	mux.HandleFunc("POST /mock/login", a.intake)
	mux.HandleFunc("POST /mock/wallet", a.intake)
	mux.HandleFunc("GET /api/events", a.read)
	mux.HandleFunc("GET /api/summary", a.read)
	mux.HandleFunc("GET /api/incidents", a.read)
	mux.HandleFunc("GET /api/audit", a.read)
	mux.HandleFunc("GET /api/integrity", a.read)
	mux.HandleFunc("GET /api/report", a.read)
	mux.HandleFunc("PATCH /api/incidents/{id}", a.mutate)
	mux.HandleFunc("POST /api/demo", a.mutate)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			if origin != "http://127.0.0.1:5187" && !(strings.HasPrefix(r.Host, "127.0.0.1:") && origin == "http://"+r.Host) {
				problem(w, 403, "Local origin required")
				return
			}
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH")
			if r.Method == "OPTIONS" {
				w.WriteHeader(204)
				return
			}
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		if r.ContentLength > maxBody && r.URL.Path != "/events" && !strings.HasPrefix(r.URL.Path, "/mock/") {
			problem(w, 413, "Payload too large")
			return
		}
		mux.ServeHTTP(w, r)
	})
}
func (a *App) fail(w http.ResponseWriter, id string, err error) {
	a.diagnostic(id, err)
	problem(w, 503, "Processing failed. Check local diagnostics before retrying.")
}
func (a *App) intake(w http.ResponseWriter, r *http.Request) {
	received := time.Now()
	var e model.Event
	err := decode(r, &e)
	a.mu.Lock()
	defer a.mu.Unlock()
	reject := func(code int, msg string) {
		id := "invalid"
		if model.ID.MatchString(e.ID) {
			id = e.ID
		}
		l := link{}
		if model.ID.MatchString(e.Identity) {
			l.Identity = e.Identity
		}
		if err := a.write(func(tx *sql.Tx) error { return audit(tx, l, "gateway", "rejection", id, msg) }); err != nil {
			a.fail(w, id, err)
			return
		}
		problem(w, code, msg)
	}
	if err != nil {
		var big *http.MaxBytesError
		if errors.As(err, &big) || r.ContentLength > maxBody {
			reject(413, "Payload too large")
		} else {
			reject(400, "Malformed JSON or field type")
		}
		return
	}
	if err = e.Validate(); err != nil {
		reject(400, err.Error())
		return
	}
	if (r.URL.Path == "/mock/login" && !e.Login()) || (r.URL.Path == "/mock/wallet" && e.Login()) {
		reject(400, "Mismatched mock service")
		return
	}
	result, err := a.process(e, received)
	if errors.Is(err, duplicate) {
		reject(409, duplicate.Error())
		return
	}
	if err != nil {
		a.fail(w, e.ID, err)
		return
	}
	reply(w, 200, result)
}
func (a *App) read(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	var data any
	var err error
	q := r.URL.Query()
	switch r.URL.Path {
	case "/api/summary":
		var allow, flag, block, open int
		err = a.db.QueryRow(`SELECT count(*) FILTER(WHERE decision='allow'), count(*) FILTER(WHERE decision='flag'), count(*) FILTER(WHERE decision='block'),(SELECT count(*) FROM incidents WHERE status='open') FROM decisions`).Scan(&allow, &flag, &block, &open)
		data = map[string]int{"allow": allow, "flag": flag, "block": block, "open": open}
	case "/api/incidents":
		var items []Item
		items, err = a.list()
		incidents := []Item{}
		for _, item := range items {
			if item.Incident != "" {
				incidents = append(incidents, item)
			}
		}
		data = incidents
	case "/api/events":
		data, err = a.list()
	case "/api/integrity":
		data, err = a.verify()
	case "/api/report":
		id := q.Get("run_id")
		if !model.ID.MatchString(id) {
			problem(w, 400, "run_id required")
			return
		}
		var m Metrics
		m, err = a.report(id)
		data = m
		if err == nil && (m.Unclassified > 0 || m.MissingActions > 0 || m.Total == 0) {
			reply(w, 422, m)
			return
		}
	case "/api/audit":
		bounds := [2]string{q.Get("from"), q.Get("to")}
		for i, v := range bounds {
			if v != "" {
				t, e := time.Parse(time.RFC3339Nano, v)
				if e != nil {
					problem(w, 400, "Invalid audit timestamp")
					return
				}
				bounds[i] = stamp(t)
			}
		}
		if bounds[1] != "" && bounds[0] > bounds[1] {
			problem(w, 400, "Invalid time range")
			return
		}
		data, err = a.history(q.Get("identity_id"), q.Get("entity_type"), bounds[0], bounds[1])
	}
	if err != nil {
		problem(w, 500, "Storage or audit integrity check failed")
		return
	}
	reply(w, 200, data)
}

var conflict = errors.New("expected open → reviewed → closed")

func (a *App) mutate(w http.ResponseWriter, r *http.Request) {
	if a.token == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+a.token)) != 1 {
		problem(w, 401, "Enter the local analyst token")
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if r.URL.Path == "/api/demo" {
		var body map[string]json.RawMessage
		if decode(r, &body) != nil || body == nil || len(body) != 0 {
			problem(w, 400, "Expected {}")
			return
		}
		run := fmt.Sprintf("demo-%d", time.Now().UnixNano())
		for _, e := range scenario.Suite(run, 42, 0) {
			if _, err := a.process(e, time.Now()); err != nil {
				a.fail(w, e.ID, err)
				return
			}
		}
		reply(w, 200, map[string]string{"run_id": run})
		return
	}
	var body struct{ Status string }
	if decode(r, &body) != nil {
		problem(w, 400, "Expected status")
		return
	}
	id := r.PathValue("id")
	err := a.write(func(tx *sql.Tx) error {
		var l link
		var status string
		if err := tx.QueryRow(`SELECT event_id,identity_id,status FROM incidents JOIN decisions USING(decision_id) JOIN events USING(event_id) WHERE incident_id=?`, id).Scan(&l.Event, &l.Identity, &status); err != nil {
			return err
		}
		if !(status == "open" && body.Status == "reviewed" || status == "reviewed" && body.Status == "closed") {
			return conflict
		}
		if _, err := tx.Exec("UPDATE incidents SET status=? WHERE incident_id=?", body.Status, id); err != nil {
			return err
		}
		return audit(tx, l, "analyst", "incident", id, status+" → "+body.Status)
	})
	if errors.Is(err, sql.ErrNoRows) {
		problem(w, 404, "Unknown incident")
		return
	}
	if errors.Is(err, conflict) {
		problem(w, 409, err.Error())
		return
	}
	if err != nil {
		a.fail(w, id, err)
		return
	}
	reply(w, 200, map[string]string{"status": body.Status})
}
