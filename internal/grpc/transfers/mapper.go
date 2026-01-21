package transfers

import (
	pb "github.com/NicholasAsimov/erc20-transfer-listener/api/proto/transfers/v1"
	"github.com/NicholasAsimov/erc20-transfer-listener/internal/storage"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func MapTransferToProto(t *storage.Transfer) *pb.Transfer {
	return &pb.Transfer{
		ChainId:      t.ChainID,
		TxHash:       t.TxHash,
		LogIndex:     uint32(t.LogIndex),
		BlockNumber:  t.BlockNumber,
		BlockHash:    t.BlockHash,
		TokenAddress: t.TokenAddress,
		From:         t.From,
		To:           t.To,
		Value:        t.Value,
		SeenAt:       timestamppb.New(t.SeenAt),
	}
}
