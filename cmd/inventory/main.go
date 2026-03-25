package main

import (
	"context"
	"log"
	"net"
	"order-system/internal/inventory"
	pb "order-system/internal/pb"

	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedInventoryServiceServer
}

func (s *server) CheckAndReduceStock(ctx context.Context, req *pb.CheckStockRequest) (*pb.CheckStockResponse, error) {
	ok := inventory.ReduceStock(req.ProductId, int(req.Quantity))
	return &pb.CheckStockResponse{Success: ok}, nil
}

func main() {
	lis, _ := net.Listen("tcp", ":50052")
	s := grpc.NewServer()
	pb.RegisterInventoryServiceServer(s, &server{})
	log.Println("Inventory Service running on :50052")
	s.Serve(lis)
}
