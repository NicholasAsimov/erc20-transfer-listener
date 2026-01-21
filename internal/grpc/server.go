package grpc

import (
	"fmt"
	"net"

	grpctransfers "github.com/NicholasAsimov/erc20-transfer-listener/internal/grpc/transfers"
	"github.com/NicholasAsimov/erc20-transfer-listener/internal/storage"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

type Server struct {
	srv *grpc.Server
	lis net.Listener
}

func NewServer(port int, store storage.TransferStore, logger *zap.Logger) (*Server, error) {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, fmt.Errorf("failed to listen: %w", err)
	}

	grpcServer := grpc.NewServer()

	// Register transfer service
	service := grpctransfers.NewTransferService(store, logger)
	grpctransfers.RegisterTransfersServiceServer(grpcServer, service)

	logger.Info("gRPC server initialized", zap.Int("port", port))

	return &Server{
		srv: grpcServer,
		lis: lis,
	}, nil
}

func (s *Server) Serve() error {
	return s.srv.Serve(s.lis)
}

func (s *Server) GracefulStop() {
	s.srv.GracefulStop()
}
