package main

import (
	"crypto/rand"
	"encoding/hex"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"whitecell/internal/gateway"
	"whitecell/internal/mock"
)

func main() {
	port := flag.Uint("port", 8080, "local HTTP port")
	path := flag.String("db", "data/whitecell.sqlite", "SQLite path")
	policy := flag.String("policy", "config/policy.json", "rule settings")
	fault := flag.String("probe-fault", "", "simulate a failed target or control probe in memory")
	flag.Parse()
	if *fault != "" && (*path != ":memory:" || (*fault != "target" && *fault != "control")) {
		log.Fatal("use -db :memory: with -probe-fault target or control")
	}
	if *port > 65535 {
		log.Fatal("invalid port")
	}
	if err := os.MkdirAll("data", 0700); err != nil {
		log.Fatal(err)
	}
	token := os.Getenv("WHITE_CELL_TOKEN")
	if token == "" {
		const file = "data/analyst.token"
		b, err := os.ReadFile(file)
		if os.IsNotExist(err) {
			var key [32]byte
			if _, err = rand.Read(key[:]); err != nil {
				log.Fatal(err)
			}
			b = []byte(hex.EncodeToString(key[:]) + "\n")
			err = os.WriteFile(file, b, 0600)
		}
		if err != nil {
			log.Fatal(err)
		}
		token = strings.TrimSpace(string(b))
	}
	if len(token) < 16 {
		log.Fatal("analyst token needs at least 16 characters")
	}
	app, err := gateway.WithMock(*path, *policy, token, mock.New(*fault))
	if err != nil {
		log.Fatal(err)
	}
	defer app.Close()
	var dashboard fs.FS
	if _, err := os.Stat("web/dist/index.html"); err == nil {
		dashboard = os.DirFS("web/dist")
	} else if !os.IsNotExist(err) {
		log.Fatal(err)
	}
	server := &http.Server{
		Addr:              fmt.Sprintf("127.0.0.1:%d", *port),
		Handler:           app.Handler(dashboard),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	listener, err := net.Listen("tcp", server.Addr)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("White Cell listening at http://%s (dashboard built: %t)", listener.Addr(), dashboard != nil)
	log.Fatal(server.Serve(listener))
}
