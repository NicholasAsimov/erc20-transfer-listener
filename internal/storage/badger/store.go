package badger

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/NicholasAsimov/erc20-transfer-listener/internal/storage"
	badgerdb "github.com/dgraph-io/badger/v4"
)

const transferPrefix = "transfer:"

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
				return txn.Set([]byte(key), data)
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

		return txn.Set([]byte(key), data)
	})
}

func (s *Store) GetTransfersByBlockRange(ctx context.Context, fromBlock, toBlock uint64) ([]*storage.Transfer, error) {
	var transfers []*storage.Transfer

	err := s.db.View(func(txn *badgerdb.Txn) error {
		it := txn.NewIterator(badgerdb.IteratorOptions{
			Prefix: []byte(transferPrefix),
		})
		defer it.Close()

		for it.Seek([]byte(transferPrefix)); it.Valid(); it.Next() {
			item := it.Item()
			key := string(item.Key())

			if len(key) < len(transferPrefix) || key[:len(transferPrefix)] != transferPrefix {
				break
			}

			value, err := item.ValueCopy(nil)
			if err != nil {
				return err
			}

			var transfer storage.Transfer
			if err := json.Unmarshal(value, &transfer); err != nil {
				return err
			}

			if transfer.BlockNumber >= fromBlock && transfer.BlockNumber <= toBlock {
				transfers = append(transfers, &transfer)
			}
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

		for it.Seek([]byte(transferPrefix)); it.Valid(); it.Next() {
			item := it.Item()
			key := string(item.Key())

			// Parse key: transfer:<chainID>:<txHash>:<logIndex>
			if len(key) < len(transferPrefix) || key[:len(transferPrefix)] != transferPrefix {
				break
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
