package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	"choice/internal/config"
	"choice/internal/db"
	grpcserver "choice/internal/grpc"
	httpserver "choice/internal/http"
	"choice/internal/repository"
)

func main() {
	// configPath := flag.String("config", "config/config.yaml", "path to config file")
	configPath := flag.String("config", "/Users/al/sites/cursor/config/config.yaml", "path to config file")
	flag.Parse()

	// logger, err := zap.NewProduction()
	logger, err := zap.NewDevelopment()
	if err != nil {
		log.Fatalf("init logger: %v", err)
	}
	defer logger.Sync() //nolint:errcheck

	cfg, err := config.Load(*configPath)
	if err != nil {
		logger.Fatal("load config", zap.Error(err))
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := db.Connect(ctx, cfg.Database.DSN())
	if err != nil {
		logger.Fatal("db connect", zap.Error(err))
	}
	defer pool.Close()

	logger.Info("connected to database")

	productRepo := repository.NewProductRepository(pool)
	commentRepo := repository.NewCommentRepository(pool)
	photoRepo := repository.NewPhotoRepository(pool)

	httpSrv := httpserver.NewServer(cfg.Server.Addr, productRepo, commentRepo, photoRepo, logger)
	grpcSrv := grpcserver.NewServer(cfg.GRPCServer.Addr, productRepo, commentRepo, logger)

	go func() {
		if err := httpSrv.Start(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("http server error", zap.Error(err))
		}
	}()
	logger.Info("HTTP server listening", zap.String("addr", cfg.Server.Addr))

	go func() {
		if err := grpcSrv.Start(); err != nil {
			logger.Fatal("grpc server error", zap.Error(err))
		}
	}()
	logger.Info("gRPC server listening", zap.String("addr", cfg.GRPCServer.Addr))

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	<-sigCh
	logger.Info("shutdown signal received")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	grpcSrv.Stop()

	if err := httpSrv.Shutdown(shutdownCtx); err != nil {
		logger.Error("http server shutdown", zap.Error(err))
	}
}
