package main

import (
	"context"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/thinhnguyen/pc-book/pb"
	"github.com/thinhnguyen/pc-book/sample"
)

func main() {
	// Create gRPC client (modern API)
	conn, err := grpc.NewClient(
		"dns:///localhost:50051", // IMPORTANT
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("cannot connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewLaptopServiceClient(conn)

	laptop := sample.NewLaptop()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := client.CreateLaptop(ctx, &pb.CreateLaptopRequest{
		Laptop: laptop,
	})
	if err != nil {
		log.Fatalf("CreateLaptop failed: %v", err)
	}

	log.Printf("✅ laptop created with ID: %s", resp.Id)
}
