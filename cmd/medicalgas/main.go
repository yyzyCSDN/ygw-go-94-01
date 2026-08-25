package main

import (
	"context"
	"log"
	"net/http"
	"time"
)

func main() {
	cfg := parseConfig()
	s := newService(cfg.dir)
	if cfg.selfcheck {
		s.runSelfCheck()
		return
	}
	go s.oxy.RunMonitor(context.Background(), 5*time.Second, 20)
	server := &http.Server{Addr: cfg.addr, Handler: s.routes()}
	log.Printf("medicalgas listening on %s", cfg.addr)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
