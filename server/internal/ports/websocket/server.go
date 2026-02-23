package websocket

import (
	"ChatGo/config"
	app "ChatGo/internal/usecase"

	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

type ServerWS struct {
	conns map[*websocket.Conn]struct{}
	app   UseCase
	mx    *sync.RWMutex
	log   *zap.SugaredLogger
}

func New(a app.App, log *zap.SugaredLogger) *ServerWS {
	return &ServerWS{
		conns: make(map[*websocket.Conn]struct{}),
		app:   a,
		mx:    &sync.RWMutex{},
		log:   log,
	}
}

// func StartWebSocketServer(ctx context.Context, s *ServerWS, conf config.ServerConf, errCh chan error) {

// 	http.HandleFunc("/", s.handlWS(ctx))

// 	addr := fmt.Sprintf(":%s", conf.Port)
// 	serv := http.Server{
// 		Addr:    addr,
// 		Handler: http.DefaultServeMux,
// 	}

// 	go func() {
// 		s.log.Infof("Starting WebSocket server on %s", addr)

// 		err := serv.ListenAndServe()
// 		if err != nil && !errors.Is(err, http.ErrServerClosed) {
// 			errCh <- err // Send error message to the channel
// 		}
// 	}()

// 	// Wait for context to be canceled
// 	select {
// 	case <-ctx.Done():
// 		s.log.Info("Start Graceful shutdown")
// 		shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
// 		defer cancelShutdown()

// 		err := serv.Shutdown(shutdownCtx)
// 		if err != nil {
// 			s.log.Errorf("HTTP server shutdown error: %s", err)
// 		}
// 	}
// }

func StartWebSocketServer(ctx context.Context, s *ServerWS, conf config.ServerConf, errCh chan error) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handlWS(ctx))

	addr := fmt.Sprintf(":%s", conf.Port)
	server := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	// ListenAndServe блокирует, поэтому внешняя горутина в app.Run достаточно
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("WebSocket server ListenAndServe error: %w", err)
	}

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("HTTP server shutdown error: %w", err)
	}

	return nil
}
