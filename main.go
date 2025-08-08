package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	tgClient "tg_bot/clients/telegram"
	"tg_bot/config"
	"tg_bot/consumer/event_consumer"
	"tg_bot/events/telegram"
	"tg_bot/logger"
	"tg_bot/storage/sqlite"
)

func main() {
	cfg, err := config.Load("config.yaml")
	if err != nil {
		panic(fmt.Sprintf("failed to load config: %v", err))
	}

	logger.Init(cfg.Logger.Level)
	defer logger.Sync()

	logger.Log.Info("Starting service")
	logger.Log.Debugw("Loaded config", "config", cfg)

	s, err := sqlite.New(cfg)
	if err != nil {
		logger.Log.Fatalf("can't connect to storage: %s", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Storage.InitTimeout)
	defer cancel()

	err = s.Init(ctx)
	if err != nil {
		logger.Log.Fatalf("can't initialize storage: %s", err)
	}
	_tgClient := tgClient.New(cfg.Telegram.Host, cfg.Telegram.Token, cfg)
	defer _tgClient.Close()

	eventsProcessor := telegram.New(_tgClient, s)

	consumer := event_consumer.New(
		eventsProcessor,
		eventsProcessor,
		cfg,
	)

	ctx, cancel = context.WithCancel(context.Background())
	defer cancel()

	go func() {
		logger.Log.Info("Consumer started")
		if err := consumer.Start(ctx); err != nil {
			logger.Log.Fatal("service is stopped", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Log.Info("Shutting down service")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer shutdownCancel()

	select {
	case <-shutdownCtx.Done():
		logger.Log.Warn("Shutdown timed out, forcing exit")
	default:
		logger.Log.Info("Service shutdown completed")
	}
}
