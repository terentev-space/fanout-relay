package main

import (
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"fanout-relay/internal/buildinfo"
	"fanout-relay/internal/config"
	"fanout-relay/internal/forwarder"
	"fanout-relay/internal/ui"
)

func main() {
	configPath := flag.String("config", "./config.yml", "path to config.yml")
	checkConfig := flag.Bool("check-config", false, "load and validate config, then exit")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		info := buildinfo.Current()
		fmt.Printf("Fanout Relay %s\n", info.Version)
		fmt.Printf("Build year: %s\n", info.BuildYear)
		fmt.Printf("Author: %s\n", info.Author)
		fmt.Printf("URL: %s\n", info.URL)
		return
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		slog.Error("config load failed", "error", err)
		os.Exit(1)
	}

	relay, err := forwarder.New(cfg)
	if err != nil {
		slog.Error("config compile failed", "error", err)
		os.Exit(1)
	}

	if *checkConfig {
		fmt.Println("config ok")
		return
	}

	relayHandler := http.Handler(relay)
	if cfg.Server.RequestTimeoutSeconds > 0 {
		relayHandler = http.TimeoutHandler(relayHandler, time.Duration(cfg.Server.RequestTimeoutSeconds)*time.Second, `{"error":"request_timeout"}`)
	}

	handler := relayHandler
	if cfg.UI.Enabled {
		hub := ui.NewHub()
		relay.SetObserver(hub)
		uiHandler := ui.NewHandler(cfg, relay, hub)
		mux := http.NewServeMux()
		uiPathWithoutSlash := strings.TrimSuffix(cfg.UI.Path, "/")
		mux.HandleFunc(uiPathWithoutSlash, func(w http.ResponseWriter, req *http.Request) {
			http.Redirect(w, req, cfg.UI.Path, http.StatusMovedPermanently)
		})
		mux.Handle(cfg.UI.Path, uiHandler)
		mux.Handle("/", relayHandler)
		handler = mux
	}

	server := &http.Server{
		Addr:              cfg.Server.Listen,
		Handler:           handler,
		ReadHeaderTimeout: time.Duration(cfg.Server.ReadHeaderTimeoutSeconds) * time.Second,
	}

	info := buildinfo.Current()
	slog.Info("starting proxy", "listen", cfg.Server.Listen, "version", info.Version, "build_year", info.BuildYear, "author", info.Author, "url", info.URL)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}
}
