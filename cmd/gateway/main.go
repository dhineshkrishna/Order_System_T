package main

import (
	"context"
	"log"
	"net/http"

	pb "order-system/internal/pb"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
)

func main() {
	ctx := context.Background()
	mux := runtime.NewServeMux()

	opts := []grpc.DialOption{grpc.WithInsecure()}
	err := pb.RegisterOrderServiceHandlerFromEndpoint(ctx, mux, "order-service:50051", opts)
	if err != nil {
		log.Fatalf("Failed to register gRPC Gateway: %v", err)
	}

	log.Println("Gateway running on :8080")
	http.ListenAndServe(":8080", mux)
}
