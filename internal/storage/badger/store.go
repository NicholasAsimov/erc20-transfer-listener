package badger

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/NicholasAsimov/erc20-transfer-listener/internal/storage"
	badgerdb "github.com/dgraph-io/badger/v4"
)

const (
	transferPrefix   = "transfer:"
	blockIndexPrefix = "blockidx:"
	lastBlockKey     = "lastblock"
)

type Store struct {
	db *badgerdb.DB
}

func NewStore(path string) (*Store, error) {
	opts := badgerdb.DefaultOptions(path)
	db, err := badgerdb.Open(opts)
	if err != nil {
		return nil, fmt.Errorf("failed to open badger db: %w", err)
	}

	return &Store{db: db}, nil
}

func (s *Store) SaveTransfer(ctx context.Context, transfer *storage.Transfer) error {
	// Dedup key: chainID:txHash:logIndex
	key := fmt.Sprintf("%s%d:%s:%d", transferPrefix, transfer.ChainID, transfer.TxHash, transfer.LogIndex)
	// Block index key for range queries: blockidx:blockNumber:chainID:txHash:logIndex
	blockIndexKey := fmt.Sprintf("%s%d:%d:%s:%d", blockIndexPrefix, transfer.BlockNumber, transfer.ChainID, transfer.TxHash, transfer.LogIndex)

	return s.db.Update(func(txn *badgerdb.Txn) error {
		// Check if already exists
		existing, err := txn.Get([]byte(key))
		if err == nil {
			// Log entry exists; check blockHash for reorg detection
			data, err := existing.ValueCopy(nil)
			if err != nil {
				return err
			}
			var existingTransfer storage.Transfer
			if err := json.Unmarshal(data, &existingTransfer); err != nil {
				return err
			}
			if existingTransfer.BlockHash != transfer.BlockHash {
				// Reorg detected: blockHash differs. Overwrite with new entry.
				data, err := json.Marshal(transfer)
				if err != nil {
					return err
				}
				if err := txn.Set([]byte(key), data); err != nil {
					return err
				}
				// Also update block index
				return txn.Set([]byte(blockIndexKey), []byte(transfer.BlockHash))
			}
			// Same blockHash, already have it
			return nil
		}
		if err != badgerdb.ErrKeyNotFound {
			return err
		}

		// New entry, save it
		data, err := json.Marshal(transfer)
		if err != nil {
			return err
		}

		if err := txn.Set([]byte(key), data); err != nil {
			return err
		}
		// Also create block index entry (stores blockHash as value for quick lookup)
		return txn.Set([]byte(blockIndexKey), []byte(transfer.BlockHash))
	})
}

func (s *Store) GetTransfersByBlockRange(ctx context.Context, fromBlock, toBlock uint64) ([]*storage.Transfer, error) {
	var transfers []*storage.Transfer

	err := s.db.View(func(txn *badgerdb.Txn) error {
		// Use block index for range queries: seek to fromBlock and iterate until toBlock
		startKey := []byte(fmt.Sprintf("%s%d:", blockIndexPrefix, fromBlock))
		endKey := []byte(fmt.Sprintf("%s%d:", blockIndexPrefix, toBlock+1))

		it := txn.NewIterator(badgerdb.IteratorOptions{
			Prefix: []byte(blockIndexPrefix),
		})
		defer it.Close()

		// Iterate through block index entries in range
		for it.Seek(startKey); it.Valid(); it.Next() {
			key := it.Item().Key()
			if bytes.Compare(key, endKey) >= 0 {
				break
			}

			// Extract transfer key from block index key: blockidx:blockNumber:chainID:txHash:logIndex
			// Get the actual transfer from main storage
			parts := bytes.Split(key[len(blockIndexPrefix):], []byte(":"))
			if len(parts) < 4 {
				continue
			}

			// Reconstruct the main transfer key
			chainID := string(parts[1])
			txHash := string(parts[2])
			logIndex := string(parts[3])
			transferKey := []byte(fmt.Sprintf("%s%s:%s:%s", transferPrefix, chainID, txHash, logIndex))

			item, err := txn.Get(transferKey)
			if err != nil {
				continue
			}

			data, err := item.ValueCopy(nil)
			if err != nil {
				continue
			}

			var transfer storage.Transfer
			if err := json.Unmarshal(data, &transfer); err != nil {
				continue
			}

			transfers = append(transfers, &transfer)
		}

		return nil
	})

	return transfers, err
}

func (s *Store) GetTransfersByTx(ctx context.Context, txHash string) ([]*storage.Transfer, error) {
	var transfers []*storage.Transfer

	err := s.db.View(func(txn *badgerdb.Txn) error {
		it := txn.NewIterator(badgerdb.IteratorOptions{
			Prefix: []byte(transferPrefix),
		})
		defer it.Close()

		// Iterate through all transfers and filter by txHash
		for it.Rewind(); it.Valid(); it.Next() {
			item := it.Item()
			key := string(item.Key())

			// Parse key: transfer:<chainID>:<txHash>:<logIndex>
			if len(key) < len(transferPrefix) || key[:len(transferPrefix)] != transferPrefix {
				continue
			}

			// Quick check if txHash is in the key
			if !strings.Contains(key, txHash) {
				continue
			}

			value, err := item.ValueCopy(nil)
			if err != nil {
				return err
			}

			var transfer storage.Transfer
			if err := json.Unmarshal(value, &transfer); err != nil {
				return err
			}

			if transfer.TxHash == txHash {
				transfers = append(transfers, &transfer)
			}
		}

		return nil
	})

	return transfers, err
}

func (s *Store) GetLastProcessedBlock(ctx context.Context) (uint64, error) {
	var blockNumber uint64

	err := s.db.View(func(txn *badgerdb.Txn) error {
		item, err := txn.Get([]byte("lastblock"))
		if err == badgerdb.ErrKeyNotFound {
			return nil
		}
		if err != nil {
			return err
		}

		value, err := item.ValueCopy(nil)
		if err != nil {
			return err
		}

		block, err := strconv.ParseUint(string(value), 10, 64)
		if err != nil {
			return err
		}

		blockNumber = block
		return nil
	})

	return blockNumber, err
}

func (s *Store) SaveLastProcessedBlock(ctx context.Context, blockNumber uint64) error {
	return s.db.Update(func(txn *badgerdb.Txn) error {
		return txn.Set([]byte("lastblock"), []byte(strconv.FormatUint(blockNumber, 10)))
	})
}

func (s *Store) Close() error {
	return s.db.Close()
}
