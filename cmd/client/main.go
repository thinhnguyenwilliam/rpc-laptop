// pc-book/cmd/client/main.go
package main

import (
	"context"
	"io"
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
		"dns:///localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("cannot connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewLaptopServiceClient(conn)

	// --- Create sample laptop ---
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

	// --- Search laptops (streaming) ---
	searchFilter := &pb.Filter{
		MaxPriceUsd: 2000,
		MinCpuCores: 4,
		MinCpuGhz:   2.5,
	}

	searchCtx, searchCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer searchCancel()

	stream, err := client.SearchLaptop(searchCtx, &pb.SearchLaptopRequest{
		Filter: searchFilter,
	})
	if err != nil {
		log.Fatalf("SearchLaptop failed: %v", err)
	}

	log.Println("🔍 Search results:")

	for {
		res, err := stream.Recv()
		if err == io.EOF {
			log.Println("✅ search completed")
			break
		}
		if err != nil {
			log.Fatalf("stream error: %v", err)
		}

		laptop := res.GetLaptop()
		log.Printf(
			"💻 ID=%s | CPU=%d cores %.2fGHz | RAM=%d %s | Price=%.2f USD",
			laptop.Id,
			laptop.Cpu.NumberCores,
			laptop.Cpu.MinGhz,
			laptop.Ram.Value,
			laptop.Ram.Unit,
			laptop.PriceUsd,
		)
	}
}
