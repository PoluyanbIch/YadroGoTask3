package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"time"

	"yadro.com/course/api/adapters/rest"
	"yadro.com/course/api/adapters/words"
	"yadro.com/course/api/config"
	"yadro.com/course/api/core"
)

func main() {
	var configPath string
	flag.StringVar(&configPath, "config", "config.yaml", "server configuration file")
	flag.Parse()

	cfg := config.MustLoad(configPath)
	fmt.Printf("Loaded config: %+v\n", cfg)

	log := mustMakeLogger(cfg.LogLevel)

	log.Info("starting server")

	wordsClient, err := words.NewClient(cfg.WordsAddress, log)
	if err != nil {
		log.Error("cannot init words adapter", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := wordsClient.Close(); err != nil {
			log.Error("closing error", "error", err)
		}
	}()
	mux := http.NewServeMux()

	pingers := map[string]core.Pinger{
		"words": wordsClient,
	}
	mux.HandleFunc("/ping", rest.NewPingHandler(log, pingers, cfg.HTTPServer.Timeout))

	mux.HandleFunc("/api/words", rest.NewWordsHandler(log, cfg, wordsClient))

	server := &http.Server{
		Addr:        cfg.HTTPServer.Address,
		ReadTimeout: cfg.HTTPServer.Timeout,
		Handler:     mux,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	go func() {
		<-ctx.Done()
		log.Info("shutting down server")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Error("server shutdown error", "error", err)
		}
	}()

	log.Info("server listening", "addr", cfg.HTTPServer.Address)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Error("server closed unexpectedly", "error", err)
	}
}

func mustMakeLogger(logLevel string) *slog.Logger {
	handler := slog.NewTextHandler(os.Stdout, nil)
	return slog.New(handler)
}
