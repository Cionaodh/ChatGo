package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"ClientChatGo/internal/config"
	"ClientChatGo/internal/ports/websocket"
	"ClientChatGo/pkg/logger"

	"golang.org/x/sync/errgroup"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())

	logg, err := logger.GetLogger()
	// if err != nil {
	// 	log.Printf("Logger error: %v", err)
	// 	return
	// }
	// defer logg.Sync()

	conf, err := config.GetConfig()
	if err != nil {
		logg.Infof("Configuration error: %v", err)
		return
	}

	// Запрашиваем имя пользователя
	username, err := GetUsername()
	if err != nil {
		logg.Infof("GetUsername() error getting user name: %v", err)
		return
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	g, ctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		return websocket.StartWebSocketClient(ctx, conf.Client, username)
	})

	go func() {
		<-stop // ждем сигнала завершения
		logg.Info("Completion signal received")

		cancel()
		logg.Info("Context closed")
	}()

	if err = g.Wait(); err != nil { // ждем завершения ф-ии StartWebSocketClient
		logg.Infof("StartWebSocketClient() error: %v", err)
	}

	logg.Info("Client Gracefully Shutdown")
}

func GetUsername() (string, error) {
	fmt.Print("Enter your name: ")

	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("console read error: %w", err)
	}
	userName := input[:len(input)-2] // убираем \r\n
	fmt.Printf("\033[1A\033[K")      // удаление строки и консоли
	return userName, nil
}
