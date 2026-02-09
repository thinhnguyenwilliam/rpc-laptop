// pc-book\cmd\server\main.go
package main

import (
	"log"
	"net"

	"google.golang.org/grpc"

	pb "github.com/thinhnguyen/pc-book/pb"
	"github.com/thinhnguyen/pc-book/service"
)

func main() {
	// Create TCP listener
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("cannot listen: %v", err)
	}

	// Create gRPC server
	grpcServer := grpc.NewServer()

	// Init store + service
	store := service.NewInMemoryLaptopStore()
	imageStore, err := service.NewDiskImageStore("images")
	if err != nil {
		log.Fatal(err)
	}
	ratingStore := service.NewInMemoryRatingStore()
	laptopServer := service.NewLaptopServer(store, imageStore, ratingStore)

	// Register service
	pb.RegisterLaptopServiceServer(grpcServer, laptopServer)

	log.Println("🚀 gRPC server listening on :50051")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("cannot serve: %v", err)
	}
}
