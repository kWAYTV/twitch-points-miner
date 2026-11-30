// Command dashboard-preview serves the dashboard with made-up history, for
// working on the page without a miner or a Twitch account:
//
//	go run ./cmd/dashboard-preview
//
// Run from the repository root, it reads the page's files from disk on every
// request, so an edit to internal/dashboard/web shows on the next reload.
package main

import (
	"flag"
	"log"
	"os"
	"os/signal"

	"github.com/kWAYTV/twitch-points-miner/internal/dashboard"
)

// webFolder holds the page's files, seen from the repository root.
const webFolder = "internal/dashboard"

func main() {
	addr := flag.String("addr", "127.0.0.1:5001", "Address to serve the preview on")
	flag.Parse()

	dir, err := os.MkdirTemp("", "dashboard-preview")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)

	clock := &clock{}
	store, err := dashboard.NewStoreAt(dir, clock.now)
	if err != nil {
		log.Fatal(err)
	}
	seed(store, clock)

	server := dashboard.NewServer(store)
	if _, err := os.Stat(webFolder + "/web/page/index.html"); err == nil {
		server.ServeWebFrom(os.DirFS(webFolder))
		log.Printf("reading the page from %s/web: an edit shows on reload", webFolder)
	}
	stop, err := server.Listen(*addr, func(err error) { log.Fatal(err) })
	if err != nil {
		log.Fatal(err)
	}
	defer stop()
	log.Printf("dashboard preview on http://%s (Ctrl+C to stop)", *addr)

	interrupted := make(chan os.Signal, 1)
	signal.Notify(interrupted, os.Interrupt)
	<-interrupted
}
