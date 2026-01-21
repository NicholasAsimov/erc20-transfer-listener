package storage

import "context"

type TransferStore interface {
	// SaveTransfer saves a transfer record, avoiding duplicates based on TxHash + LogIndex
	SaveTransfer(ctx context.Context, transfer *Transfer) error

	// GetTransfersByBlockRange retrieves transfers within a block range
	GetTransfersByBlockRange(ctx context.Context, fromBlock, toBlock uint64) ([]*Transfer, error)

	// GetTransfersByTx retrieves all transfers for a given transaction hash
	GetTransfersByTx(ctx context.Context, txHash string) ([]*Transfer, error)

	// GetLastProcessedBlock retrieves the last block that was processed
	GetLastProcessedBlock(ctx context.Context) (uint64, error)

	// SaveLastProcessedBlock saves the last processed block number
	SaveLastProcessedBlock(ctx context.Context, blockNumber uint64) error

	// Close closes the store
	Close() error
}
