package grpcserver

import (
	"context"
	"log"
	"net"

	"google.golang.org/grpc"

	"realtime-mempool-monitor/internal/storage"
	pb "realtime-mempool-monitor/proto/analytics"
)

type Server struct {
	pb.UnimplementedAnalyticsServiceServer
}

func (s *Server) GetLatestTxs(ctx context.Context, req *pb.LatestTxRequest) (*pb.LatestTxResponse, error) {
	txs, err := storage.GetLatestTXs(int(req.Limit))
	if err != nil {
		return nil, err
	}

	resp := &pb.LatestTxResponse{}

	for _, tx := range txs {
		resp.Txs = append(resp.Txs, &pb.Transaction{
			Hash:     tx.Hash,
			From:     tx.From,
			To:       tx.To,
			GasPrice: tx.GasPrice,
			Time:     tx.Time,
		})
	}

	return resp, nil
}

func StartGRPCServer() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("❌ Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()

	pb.RegisterAnalyticsServiceServer(grpcServer, &Server{})

	log.Println("🟣 gRPC Server running on :50051")

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("❌ Failed to serve gRPC: %v", err)
	}
}
