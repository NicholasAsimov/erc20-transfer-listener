package indexer

import (
	"context"
	"fmt"
	"time"

	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/NicholasAsimov/erc20-transfer-listener/internal/eth"
	"github.com/NicholasAsimov/erc20-transfer-listener/internal/storage"
	"go.uber.org/zap"
)

type Processor struct {
	ethClient    *eth.Client
	store        storage.TransferStore
	logger       *zap.Logger
	tokenAddress string
	chainID      uint64
}

func NewProcessor(ethClient *eth.Client, store storage.TransferStore, logger *zap.Logger, tokenAddress string, chainID uint64) *Processor {
	return &Processor{
		ethClient:    ethClient,
		store:        store,
		logger:       logger,
		tokenAddress: tokenAddress,
		chainID:      chainID,
	}
}

func (p *Processor) Start(ctx context.Context) {
	listener, err := eth.NewListener(p.ethClient, p.tokenAddress, p.logger)
	if err != nil {
		p.logger.Error("Failed to create listener", zap.Error(err))
		return
	}

	// On startup: read lastProcessedBlock and backfill
	lastBlock, err := p.store.GetLastProcessedBlock(ctx)
	if err != nil {
		p.logger.Error("Failed to get last processed block", zap.Error(err))
		return
	}

	if lastBlock == 0 {
		p.logger.Info("No previous state; will start from latest block")
	} else {
		p.logger.Info("Backfilling from block", zap.Uint64("lastBlock", lastBlock))
		if err := p.backfill(ctx, listener, lastBlock+1); err != nil {
			p.logger.Error("Backfill failed", zap.Error(err))
			return
		}
	}

	// Now subscribe to live logs
	p.logger.Info("Switching to live subscription")
	logs, err := listener.SubscribeFilterLogs(ctx)
	if err != nil {
		p.logger.Error("Failed to subscribe to logs", zap.Error(err))
		return
	}

	for log := range logs {
		transfer, err := listener.DecodeTransferLog(p.chainID, log)
		if err != nil {
			p.logger.Error("Failed to decode transfer log", zap.Error(err))
			continue
		}

		if err := p.store.SaveTransfer(ctx, transfer); err != nil {
			p.logger.Error("Failed to save transfer", zap.Error(err))
			continue
		}

		p.logger.Info("Transfer indexed",
			zap.String("txHash", transfer.TxHash),
			zap.Uint64("blockNumber", transfer.BlockNumber),
		)

		// Update last processed block
		if err := p.store.SaveLastProcessedBlock(ctx, transfer.BlockNumber); err != nil {
			p.logger.Error("Failed to save last block", zap.Error(err))
		}
	}
}

func (p *Processor) backfill(ctx context.Context, listener *eth.Listener, fromBlock uint64) error {
	p.logger.Info("Starting backfill", zap.Uint64("fromBlock", fromBlock))

	client := p.ethClient.GetClient()
	header, err := client.HeaderByNumber(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to get latest block: %w", err)
	}
	toBlock := header.Number.Uint64()

	// Backfill in chunks to avoid overwhelming the RPC
	const chunkSize = 1000
	for start := fromBlock; start <= toBlock; start += chunkSize {
		end := start + chunkSize - 1
		if end > toBlock {
			end = toBlock
		}

		p.logger.Info("Backfilling chunk", zap.Uint64("start", start), zap.Uint64("end", end))

		logs, err := listener.FilterLogsByBlockRange(ctx, start, end)
		if err != nil {
			return fmt.Errorf("failed to filter logs [%d, %d]: %w", start, end, err)
		}

		for _, log := range logs {
			transfer, err := listener.DecodeTransferLog(p.chainID, log)
			if err != nil {
				p.logger.Error("Failed to decode backfilled log", zap.Error(err))
				continue
			}

			if err := p.store.SaveTransfer(ctx, transfer); err != nil {
				p.logger.Error("Failed to save backfilled transfer", zap.Error(err))
				continue
			}
		}

		if err := p.store.SaveLastProcessedBlock(ctx, end); err != nil {
			p.logger.Error("Failed to save checkpoint", zap.Error(err))
		}
	}

	p.logger.Info("Backfill complete")
	return nil
