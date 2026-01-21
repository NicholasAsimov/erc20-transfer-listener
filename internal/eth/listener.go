package eth

import (
	"context"
	"math/big"

	"github.com/NicholasAsimov/erc20-transfer-listener/internal/storage"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"go.uber.org/zap"
)

type Listener struct {
	client       *Client
	logger       *zap.Logger
	tokenAddress common.Address
}

func NewListener(client *Client, tokenAddress string, logger *zap.Logger) (*Listener, error) {
	return &Listener{
		client:       client,
		logger:       logger,
		tokenAddress: common.HexToAddress(tokenAddress),
	}, nil
}

func (l *Listener) SubscribeFilterLogs(ctx context.Context) (<-chan types.Log, error) {
	query := ethereum.FilterQuery{
		Addresses: []common.Address{l.tokenAddress},
		Topics:    [][]common.Hash{{TransferEventSignature}},
	}

	return l.client.client.SubscribeFilterLogs(ctx, query)
}

func (l *Listener) DecodeTransferLog(log types.Log) (*storage.Transfer, error) {
	if len(log.Topics) < 4 || len(log.Data) < 32 {
		return nil, ErrInvalidLogFormat
	}

	from := common.HexToAddress(log.Topics[1].Hex())
	to := common.HexToAddress(log.Topics[2].Hex())

	value := new(big.Int).SetBytes(log.Data)

	return &storage.Transfer{
		TxHash:       log.TxHash.Hex(),
		LogIndex:     uint(log.Index),
		BlockNumber:  log.BlockNumber,
		BlockHash:    log.BlockHash.Hex(),
		TokenAddress: log.Address.Hex(),
		From:         from.Hex(),
		To:           to.Hex(),
		Value:        value.String(),
		SeenAt:       nil,
	}, nil
}

// TransferEventSignature is the keccak256 hash of "Transfer(address,address,uint256)"
var TransferEventSignature = common.HexToHash("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef")
