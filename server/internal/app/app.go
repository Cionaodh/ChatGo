package app

import (
	"ChatGo/config"
	"ChatGo/internal/ports/websocket"
	"ChatGo/internal/repo/pgrepo"
	"ChatGo/internal/usecase"
	"ChatGo/pkg/client/postgresql"
	"context"
	"os/signal"
	"sync"
	"syscall"

	"go.uber.org/zap"
)

func Run(cfg *config.Config, logger *zap.SugaredLogger) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	logger.Info("Starting application")

	// Repository
	dbConn, err := postgresql.CreateDB(ctx, config.StorageConf(cfg.Storage))
	if err != nil {
		logger.Errorf("Database connection error: %v", err)
		return
	}
	defer dbConn.Close()
	logger.Info("Database connected successfully")

	// Use-case
	uc := usecase.New(pgrepo.New(dbConn, logger))
	logger.Info("Use-case layer initialized")

	// WebSocket server
	servWS := websocket.New(uc, logger)
	errCh := make(chan error, 1)
	wg := &sync.WaitGroup{}
	wg.Add(1)

	go func() {
		defer wg.Done()
		logger.Infof("Starting WebSocket server on %s", cfg.Server.Port)
		if err := websocket.StartWebSocketServer(ctx, servWS, cfg.Server, errCh); err != nil {
			errCh <- err
		}
	}()

	// Контекст с сигналами завершения
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	logger.Info("Application is ready and waiting for termination signals")

	// Waiting for a termination signal or server error
	select {
	case <-ctx.Done():
		logger.Info("Termination signal received")
	case err := <-errCh:
		if err != nil {
			logger.Errorf("WebSocket server error: %v", err)
		}
	}

	// Cancel the context to signal the HTTP server to stop
	cancel()
	// Wait for the server to shut down
	wg.Wait()

	logger.Info("Application stopped gracefully")
}
