// pc-book/cmd/client/main.go
package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"

	"github.com/thinhnguyen/pc-book/client"
	pb "github.com/thinhnguyen/pc-book/pb"
	"github.com/thinhnguyen/pc-book/sample"
)

const (
	serverAddr = "dns:///localhost:50051"
	timeout    = 5 * time.Second
)

const maxChunkSize = 1024 * 32 // 32 KB

func loadTLSCredentials() (credentials.TransportCredentials, error) {
	// Load CA certificate
	pemServerCA, err := os.ReadFile("cert/ca.pem")
	if err != nil {
		return nil, err
	}

	certPool := x509.NewCertPool()
	if !certPool.AppendCertsFromPEM(pemServerCA) {
		return nil, err
	}

	config := &tls.Config{
		RootCAs:    certPool,
		ServerName: "localhost", // MUST match SAN
	}

	return credentials.NewTLS(config), nil
}

func newClientConn() *grpc.ClientConn {
	tlsCreds, err := loadTLSCredentials()
	if err != nil {
		log.Fatalf("cannot load TLS credentials: %v", err)
	}

	// 1️⃣ base connection (NO interceptor)
	baseConn, err := grpc.Dial(
		serverAddr,
		grpc.WithTransportCredentials(tlsCreds),
	)
	if err != nil {
		log.Fatalf("cannot connect: %v", err)
	}

	// 2️⃣ auth client
	authService := pb.NewAuthServiceClient(baseConn)
	authClient := client.NewAuthClient(
		authService,
		"admin",     // username
		"secret123", // password
	)

	// 3️⃣ protected methods
	authMethods := map[string]bool{
		"/pb.LaptopService/CreateLaptop": true,
		"/pb.LaptopService/UploadImage":  true,
		"/pb.LaptopService/RateLaptop":   true,
	}

	// 4️⃣ auth interceptor
	authInterceptor, err := client.NewAuthInterceptor(
		authClient,
		authMethods,
		30*time.Minute,
	)
	if err != nil {
		log.Fatalf("cannot create auth interceptor: %v", err)
	}

	// 5️⃣ final connection WITH interceptor
	conn, err := grpc.Dial(
		serverAddr,
		grpc.WithTransportCredentials(tlsCreds),
		grpc.WithUnaryInterceptor(authInterceptor.Unary()),
		grpc.WithStreamInterceptor(authInterceptor.Stream()),
	)
	if err != nil {
		log.Fatalf("cannot connect: %v", err)
	}

	return conn
}

func uploadImage(
	client pb.LaptopServiceClient,
	laptopID string,
	imagePath string,
) {

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	stream, err := client.UploadImage(ctx)
	if err != nil {
		log.Fatalf("cannot upload image: %v", err)
	}

	// 1️⃣ Send image info
	imageType := filepath.Ext(imagePath)[1:] // jpg / png

	err = stream.Send(&pb.UploadImageRequest{
		Data: &pb.UploadImageRequest_Info{
			Info: &pb.ImageInfo{
				LaptopId:  laptopID,
				ImageType: imageType,
			},
		},
	})
	if err != nil {
		log.Fatalf("cannot send image info: %v", err)
	}

	// 2️⃣ Send image chunks
	file, err := os.Open(imagePath)
	if err != nil {
		log.Fatalf("cannot open image: %v", err)
	}
	defer file.Close()

	buf := make([]byte, maxChunkSize)

	for {
		n, err := file.Read(buf)
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatalf("cannot read image: %v", err)
		}

		err = stream.Send(&pb.UploadImageRequest{
			Data: &pb.UploadImageRequest_ChunkData{
				ChunkData: buf[:n],
			},
		})
		if err != nil {
			log.Fatalf("cannot send chunk: %v", err)
		}
	}

	// 3️⃣ Close stream and receive response
	res, err := stream.CloseAndRecv()
	if err != nil {
		log.Fatalf("cannot receive response: %v", err)
	}

	log.Printf("🖼 uploaded image id=%s size=%d bytes", res.Id, res.Size)
}

func main() {
	conn := newClientConn()
	defer conn.Close()

	client := pb.NewLaptopServiceClient(conn)

	// 1️⃣ Create laptops and collect IDs
	laptopIDs := createSampleLaptops(client, 20)

	// 2️⃣ Upload image for first laptop
	uploadImage(client, laptopIDs[0], "testdata/laptop.jpg")

	// 3️⃣ Search laptops
	searchLaptops(client)

	// 4️⃣ Rate a laptop
	rateLaptop(client, laptopIDs[0])
}

func rateLaptop(client pb.LaptopServiceClient, laptopID string) {
	log.Println("⭐ rating laptop:", laptopID)

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	stream, err := client.RateLaptop(ctx)
	if err != nil {
		log.Fatalf("cannot rate laptop: %v", err)
	}

	// example scores
	scores := []float64{5, 4.5, 4, 5, 3.5}

	for _, score := range scores {
		err := stream.Send(&pb.RateLaptopRequest{
			LaptopId: laptopID,
			Score:    score,
		})
		if err != nil {
			log.Fatalf("cannot send rating: %v", err)
		}

		log.Printf("➡️ sent score %.1f", score)
	}

	// close stream & receive response
	resp, err := stream.CloseAndRecv()
	if err != nil {
		log.Fatalf("cannot receive rating response: %v", err)
	}

	log.Printf(
		"⭐ rating result for %s → count=%d avg=%.2f",
		resp.LaptopId,
		resp.RateCount,
		resp.AverageScore,
	)
}

func createSampleLaptops(client pb.LaptopServiceClient, count int) []string {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	ids := make([]string, 0, count)

	for i := 0; i < count; i++ {
		laptop := sample.NewLaptop()

		resp, err := client.CreateLaptop(ctx, &pb.CreateLaptopRequest{
			Laptop: laptop,
		})
		if err != nil {
			log.Fatalf("CreateLaptop failed: %v", err)
		}

		log.Printf("✅ created laptop %d with ID: %s", i+1, resp.Id)
		ids = append(ids, resp.Id)
	}

	return ids
}

func searchLaptops(client pb.LaptopServiceClient) {
	filter := &pb.Filter{
		MaxPriceUsd: 2000,
		MinCpuCores: 4,
		MinCpuGhz:   2.5,
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	stream, err := client.SearchLaptop(ctx, &pb.SearchLaptopRequest{
		Filter: filter,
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

		printLaptop(res.GetLaptop())
	}
}
func printLaptop(laptop *pb.Laptop) {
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
