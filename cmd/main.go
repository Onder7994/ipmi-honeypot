package main

import (
	"context"
	"go-ipmi/internal/config"
	"go-ipmi/internal/middlware"
	"go-ipmi/internal/proxy"
	"log"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg := config.Load()

	if err := middlware.InitLogger(cfg.LogFile); err != nil {
		log.Fatalf("logger init: %v", err)
	}
	defer middlware.CloseLogger()
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Printf("ipmi honeypot starting: listen=%s backend=%s idleTTL=%s log=%s", cfg.ListenAddr, cfg.BackendAddr, cfg.IdleTTL, cfg.LogFile)
	if err := proxy.Run(ctx, cfg); err != nil {
		log.Printf("proxy exited: %v", err)
		time.Sleep(200 * time.Microsecond)
	}
}
