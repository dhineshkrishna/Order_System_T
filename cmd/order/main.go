package main

import (
	"context"
	"log"
	"net"
	"order-system/internal/kafka"
	"order-system/internal/order"
	pb "order-system/internal/pb"

	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedOrderServiceServer
}

func (s *server) CreateOrder(ctx context.Context, req *pb.CreateOrderRequest) (*pb.CreateOrderResponse, error) {
	success := order.CheckInventory(req.ProductId, int(req.Quantity))
	if !success {
		return &pb.CreateOrderResponse{OrderId: "", Status: "failed"}, nil
	}

	orderID := order.CreateOrder(req.UserId, req.ProductId, int(req.Quantity))
	kafka.ProduceOrder(orderID) // async event
	return &pb.CreateOrderResponse{OrderId: orderID, Status: "created"}, nil
}

func main() {
	lis, _ := net.Listen("tcp", ":50051")
	s := grpc.NewServer()
	pb.RegisterOrderServiceServer(s, &server{})
	log.Println("Order Service running on :50051")
	s.Serve(lis)
}
