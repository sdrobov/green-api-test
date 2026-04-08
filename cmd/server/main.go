package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"green-api-test/internal/adapters/inbound/httpapi"
	"green-api-test/internal/adapters/outbound/greenapi"
	"green-api-test/internal/core/service"
	"green-api-test/internal/platform/config"
)

func main() {
	if err := run(); err != nil {
		os.Exit(1)
	}
}

func run() error {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load config", slog.Any("error", err))
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	httpClient := &http.Client{Timeout: cfg.GreenAPI.Timeout}
	greenAPIClient := greenapi.NewClient(cfg.GreenAPI, httpClient, logger)
	methodService := service.NewMethodService(greenAPIClient, logger)
	handler, err := httpapi.NewHandler(methodService, logger)
	if err != nil {
		logger.Error("failed to initialize http handler", slog.Any("error", err))
		return err
	}

	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: handler,
		BaseContext: func(net.Listener) context.Context {
			return ctx
		},
		ReadHeaderTimeout: cfg.HTTP.ReadHeaderTimeout,
		ReadTimeout:       cfg.HTTP.ReadTimeout,
		WriteTimeout:      cfg.HTTP.WriteTimeout,
		IdleTimeout:       cfg.HTTP.IdleTimeout,
	}

	errorCh := make(chan error, 1)
	go func() {
		logger.Info("server starting", slog.String("addr", server.Addr))
		errorCh <- server.ListenAndServe()
	}()

	select {
	case err := <-errorCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server stopped unexpectedly", slog.Any("error", err))
			return err
		}
	case <-ctx.Done():
		logger.Info("shutdown signal received", slog.Any("reason", ctx.Err()))
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", slog.Any("error", err))
		return err
	}

	logger.Info("server stopped")
	return nil
}
