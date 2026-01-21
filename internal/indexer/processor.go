package indexer

import (
	"context"
	"time"

	"github.com/NicholasAsimov/erc20-transfer-listener/internal/eth"
	"github.com/NicholasAsimov/erc20-transfer-listener/internal/storage"
	"go.uber.org/zap"
)

type Processor struct {
	ethClient    *eth.Client
	store        storage.TransferStore
	logger       *zap.Logger
	tokenAddress string
}

func NewProcessor(ethClient *eth.Client, store storage.TransferStore, logger *zap.Logger, tokenAddress string) *Processor {
	return &Processor{
		ethClient:    ethClient,
		store:        store,
		logger:       logger,
		tokenAddress: tokenAddress,
	}
}

func (p *Processor) Start(ctx context.Context) {
	listener, err := eth.NewListener(p.ethClient, p.tokenAddress, p.logger)
	if err != nil {
		p.logger.Error("Failed to create listener", zap.Error(err))
		return
	}

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			p.logger.Info("Processor stopped")
			return
		case <-ticker.C:
			logs, err := listener.SubscribeFilterLogs(ctx)
			if err != nil {
				p.logger.Error("Failed to subscribe to logs", zap.Error(err))
				continue
			}

			for log := range logs {
				transfer, err := listener.DecodeTransferLog(log)
				if err != nil {
					p.logger.Error("Failed to decode transfer log", zap.Error(err))
					continue
				}

				if err := p.store.SaveTransfer(ctx, transfer); err != nil {
					p.logger.Error("Failed to save transfer", zap.Error(err))
					continue
				}

				p.logger.Info("Transfer saved",
					zap.String("txHash", transfer.TxHash),
					zap.Uint64("blockNumber", transfer.BlockNumber),
				)

				// Update last processed block
				if err := p.store.SaveLastProcessedBlock(ctx, transfer.BlockNumber); err != nil {
					p.logger.Error("Failed to save last block", zap.Error(err))
				}
			}
		}
	}
}
