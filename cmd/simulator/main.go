// Command simulator submits only the built-in synthetic dataset to a loopback gateway.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
	"whitecell/internal/model"
	"whitecell/internal/scenario"
)

type seal struct {
	Count int
	Head  string
}
type report struct {
	Dataset        string
	Run            string
	Seed           int64
	Streams, Sent  int
	DecisionDigest string
	Metrics        json.RawMessage
}

var client = &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func call(url string, event *model.Event) ([]byte, error) {
	var resp *http.Response
	var err error
	if event == nil {
		resp, err = client.Get(url)
	} else {
		payload, err2 := json.Marshal(event)
		if err2 != nil {
			return nil, err2
		}
		resp, err = client.Post(url, "application/json", bytes.NewReader(payload))
	}
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, b)
	}
	return b, err
}
func main() {
	port := flag.Uint("port", 8080, "local control plane port")
	seed := flag.Int64("seed", 42, "dataset seed")
	streams := flag.Int("streams", 4, "independent identities in parallel")
	run := flag.String("run", "mixed", "fresh run ID (max 40 characters)")
	check := flag.String("check", "", "verify unchanged database against a saved report")
	flag.Parse()
	base := fmt.Sprintf("http://127.0.0.1:%d", *port)
	if *check != "" {
		b, err := os.ReadFile(*check)
		if err != nil {
			log.Fatal(err)
		}
		var saved struct{ Metrics struct{ Seal seal } }
		if err = json.Unmarshal(b, &saved); err != nil {
			log.Fatal(err)
		}
		live, err := call(base+"/api/integrity", nil)
		if err != nil {
			log.Fatal(err)
		}
		var current seal
		if json.Unmarshal(live, &current) != nil || current.Head == "" || current != saved.Metrics.Seal {
			log.Fatal("audit head differs from retained report")
		}
		fmt.Println("Audit chain matches retained report")
		return
	}
	if *streams < 1 || *streams > 64 || !model.ID.MatchString(*run) || len(*run) > 40 {
		log.Fatal("use 1–64 streams and a short run ID")
	}
	var wg sync.WaitGroup
	results := make([][]byte, *streams)
	failures := make([]error, *streams)
	for i := range results {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for _, e := range scenario.Suite(*run, *seed, i) {
				path := "/mock/wallet"
				if e.Login() {
					path = "/mock/login"
				}
				b, err := call(base+path, &e)
				if err != nil {
					failures[i] = fmt.Errorf("%s: %w", e.ID, err)
					return
				}
				var response struct {
					Event    string `json:"event_id"`
					Decision string
					Served   bool
				}
				if json.Unmarshal(b, &response) != nil || response.Event != e.ID || response.Decision == "" || response.Served != (response.Decision != "block") {
					failures[i] = fmt.Errorf("directive mismatch for %s", e.ID)
					return
				}
				results[i] = append(results[i], b...)
			}
		}(i)
	}
	wg.Wait()
	hash := sha256.New()
	for i, err := range failures {
		if err != nil {
			log.Fatal(err)
		}
		hash.Write(results[i])
	}
	b, err := call(base+"/api/report?run_id="+*run, nil)
	if err != nil {
		log.Fatal(err)
	}
	var summary struct {
		Total    int
		Policies map[string]int
	}
	sent := *streams * len(scenario.Suite(*run, *seed, 0))
	if json.Unmarshal(b, &summary) != nil || summary.Total != sent || len(summary.Policies) != 1 {
		log.Fatal("incomplete or mixed-policy run")
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err = enc.Encode(report{scenario.Version, *run, *seed, *streams, sent, fmt.Sprintf("%x", hash.Sum(nil)), b}); err != nil {
		log.Fatal(err)
	}
}
