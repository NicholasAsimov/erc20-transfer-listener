package transfers

import (
	"context"

	pb "github.com/NicholasAsimov/erc20-transfer-listener/api/proto/transfers/v1"
	"github.com/NicholasAsimov/erc20-transfer-listener/internal/storage"
	"go.uber.org/zap"
)

type TransferService struct {
	pb.UnimplementedTransfersServiceServer
	store  storage.TransferStore
	logger *zap.Logger
}

func NewTransferService(store storage.TransferStore, logger *zap.Logger) *TransferService {
	return &TransferService{
		store:  store,
		logger: logger,
	}
}

func (s *TransferService) ListTransfers(ctx context.Context, req *pb.ListTransfersRequest) (*pb.ListTransfersResponse, error) {
	transfers, err := s.store.GetTransfersByBlockRange(ctx, req.FromBlock, req.ToBlock)
	if err != nil {
		s.logger.Error("Failed to list transfers", zap.Error(err))
		return nil, err
	}

	pbTransfers := make([]*pb.Transfer, len(transfers))
	for i, t := range transfers {
		pbTransfers[i] = MapTransferToProto(t)
	}

	return &pb.ListTransfersResponse{
		Transfers: pbTransfers,
	}, nil
}

func (s *TransferService) GetTransfersByTx(ctx context.Context, req *pb.GetTransfersByTxRequest) (*pb.GetTransfersByTxResponse, error) {
	transfers, err := s.store.GetTransfersByTx(ctx, req.TxHash)
	if err != nil {
		s.logger.Error("Failed to get transfers by tx", zap.Error(err))
		return nil, err
	}

	pbTransfers := make([]*pb.Transfer, len(transfers))
	for i, t := range transfers {
		pbTransfers[i] = MapTransferToProto(t)
	}

	return &pb.GetTransfersByTxResponse{
		Transfers: pbTransfers,
	}, nil
}
