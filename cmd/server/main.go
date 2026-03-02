package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"
	"record-sync/container"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	c, err := container.New()
	if err != nil {
		panic(err)
	}

	c.Pool.Start(ctx)

	httpServer := &http.Server{
		Addr:    ":8080",
		Handler: c.Ingress.Handler(),
	}

	go func() {
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			c.Logger.Fatal("http server failed", zap.Error(err))
		}
	}()

	c.Logger.Info("sync service started", zap.String("addr", httpServer.Addr))

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		c.Logger.Error("http shutdown failed", zap.Error(err))
	}

	c.Logger.Info("sync service stopped")
}
