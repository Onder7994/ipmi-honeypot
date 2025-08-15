package config

import (
	"os"
	"strings"
	"time"

	"github.com/spf13/pflag"
)

type Config struct {
	ListenAddr  string
	BackendAddr string
	IdleTTL     time.Duration
	LogFile     string
}

func Load() Config {
	c := Config{
		ListenAddr:  getEnv("LISTEN_ADDR", ":623"),
		BackendAddr: getEnv("BACKEND_ADDR", "ipmi-sim:623"),
		IdleTTL:     getEnvDur("IDLE_TTL", 2*time.Minute),
		LogFile:     getEnv("APP_LOG_FILE", "/var/log/honeypot/go_proxy_ipmi.json"),
	}
	listen := pflag.String("listen", c.ListenAddr, "listen UDP address")
	backend := pflag.String("backend", c.BackendAddr, "backend UDP address (ipmi_sim)")
	idle := pflag.Duration("idle-ttl", c.IdleTTL, "per-client idle TTL")
	logf := pflag.String("log", c.LogFile, "log file path or '-' for stdout")
	pflag.Parse()

	c.ListenAddr = *listen
	c.BackendAddr = *backend
	c.IdleTTL = *idle
	c.LogFile = *logf
	return c
}

func getEnv(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func getEnvDur(k string, def time.Duration) time.Duration {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return def
	}
	return d
}
