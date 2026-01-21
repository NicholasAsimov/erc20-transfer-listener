package storage

import "time"

type Transfer struct {
	ChainID      uint64 // Dedup key: chainID + txHash + logIndex
	TxHash       string
	LogIndex     uint
	BlockNumber  uint64
	BlockHash    string
	TokenAddress string
	From         string
	To           string
	Value        string
	SeenAt       time.Time
}
