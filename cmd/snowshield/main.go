package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/wyw14/cry-119/internal/api"
)

func main() {
	dataDir := os.Getenv("SNOWSHIELD_DATA_DIR")
	if dataDir == "" {
		dataDir = "data"
	}
	address := os.Getenv("SNOWSHIELD_ADDR")
	if address == "" {
		address = "127.0.0.1:21219"
	}
	runtime, err := api.NewRuntime(dataDir)
	if err != nil {
		log.Fatal(err)
	}
	server := api.NewServer(runtime)
	httpServer := &http.Server{
		Addr: address, Handler: server.Handler(), ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second,
	}
	errChannel := make(chan error, 1)
	go func() {
		errChannel <- httpServer.ListenAndServe()
	}()
	signalChannel := make(chan os.Signal, 1)
	signal.Notify(signalChannel, syscall.SIGINT, syscall.SIGTERM)
	select {
	case signalValue := <-signalChannel:
		log.Printf("shutdown requested by %s", signalValue)
	case serveErr := <-errChannel:
		if !errors.Is(serveErr, http.ErrServerClosed) {
			log.Fatal(serveErr)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(ctx); err != nil {
		log.Printf("shutdown failed: %v", err)
	}
}
