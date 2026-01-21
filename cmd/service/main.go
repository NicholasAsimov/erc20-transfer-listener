package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/NicholasAsimov/erc20-transfer-listener/internal/config"
	"github.com/NicholasAsimov/erc20-transfer-listener/internal/eth"
	"github.com/NicholasAsimov/erc20-transfer-listener/internal/grpc"
	"github.com/NicholasAsimov/erc20-transfer-listener/internal/indexer"
	"github.com/NicholasAsimov/erc20-transfer-listener/internal/storage/badger"
	"go.uber.org/zap"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize logger
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer logger.Sync()

	// Initialize storage
	store, err := badger.NewStore(cfg.Data.Path)
	if err != nil {
		logger.Fatal("Failed to initialize storage", zap.Error(err))
	}
	defer store.Close()

	// Initialize Ethereum client
	ethClient, err := eth.NewClient(cfg.Ethereum.WSURL, logger)
	if err != nil {
		logger.Fatal("Failed to initialize Ethereum client", zap.Error(err))
	}
	defer ethClient.Close()

	// Get chain ID from network
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	chainID, err := ethClient.GetClient().NetworkID(ctx)
	cancel()
	if err != nil {
		logger.Fatal("Failed to get network ID", zap.Error(err))
	}

	// Initialize indexer with chainID
	proc := indexer.NewProcessor(ethClient, store, logger, cfg.Ethereum.TokenAddress, chainID.Uint64())

	// Initialize gRPC server
	grpcServer, err := grpc.NewServer(cfg.GRPC.Port, store, logger)
	if err != nil {
		logger.Fatal("Failed to initialize gRPC server", zap.Error(err))
	}

	// Start listening for transfers
	ctx, cancel = context.WithCancel(context.Background())
	defer cancel()

	go proc.Start(ctx)
	go func() {
		if err := grpcServer.Serve(); err != nil {
			logger.Error("gRPC server error", zap.Error(err))
		}
	}()

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	<-sigChan
	logger.Info("Shutting down...")

	cancel()
	grpcServer.GracefulStop()
	logger.Info("Shutdown complete")
}
