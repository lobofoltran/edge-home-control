package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"edge-home-control/internal/api"
	"edge-home-control/internal/automations"
	"edge-home-control/internal/config"
	"edge-home-control/internal/mqtt"
	"edge-home-control/internal/pihole"
	"edge-home-control/internal/storage"
)

func main() {
	// ─────────────────────────────────────────────
	// Logger (structured, journald-friendly)
	// ─────────────────────────────────────────────
	logger := slog.New(
		slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		}),
	)
	slog.SetDefault(logger)

	logger.Info("starting edge home control backend")

	// ─────────────────────────────────────────────
	// Load configuration
	// ─────────────────────────────────────────────
	cfg := config.Load()

	logger.Info(
		"configuration loaded",
		"http_addr", cfg.HttpAddr,
		"mqtt_broker", cfg.MqttBroker,
		"pihole_url", cfg.PiholeURL,
	)

	// ─────────────────────────────────────────────
	// MQTT Client
	// ─────────────────────────────────────────────
	mqttClient := mqtt.New(cfg)
	mqttClient.Connect()

	// ─────────────────────────────────────────────
	// Pi-hole Client
	// ─────────────────────────────────────────────
	piholeClient := &pihole.Client{
		BaseURL: cfg.PiholeURL,
		APIKey:  cfg.PiholeKey,
	}

	// ─────────────────────────────────────────────
	// Automation Engine
	// ─────────────────────────────────────────────
	engine := automations.NewEngine(mqttClient, piholeClient)
	engine.LoadDefaultRules()
	engine.Start()

	logger.Info("automation engine started")

	// Garantir diretório de dados
	_ = os.MkdirAll("data", 0755)

	store, err := storage.NewEventStore("data/events.db")
	if err != nil {
		logger.Error("failed to init event store", "error", err)
		os.Exit(1)
	}
	// ─────────────────────────────────────────────
	// MQTT Subscriber → Events → Engine
	// ─────────────────────────────────────────────
	subscriber := mqtt.NewSubscriber(
		mqttClient,
		store,
		engine.Emit,
	)
	subscriber.Start()

	logger.Info("mqtt subscriber started")

	// ─────────────────────────────────────────────
	// HTTP API
	// ─────────────────────────────────────────────
	router := api.NewRouter(cfg, mqttClient, store)

	server := &http.Server{
		Addr:         cfg.HttpAddr,
		Handler:      router,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// ─────────────────────────────────────────────
	// Graceful shutdown handling
	// ─────────────────────────────────────────────
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	go func() {
		logger.Info("http server listening", "addr", cfg.HttpAddr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("http server error", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	logger.Info("shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
	} else {
		logger.Info("server shut down gracefully")
	}

	logger.Info("backend stopped")
}
