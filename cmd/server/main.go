// pc-book\cmd\server\main.go
package main

import (
	"crypto/tls"
	"crypto/x509"
	"log"
	"net"
	"os"
	"time"

	"google.golang.org/grpc"

	"github.com/thinhnguyen/pc-book/interceptor"
	pb "github.com/thinhnguyen/pc-book/pb"
	"github.com/thinhnguyen/pc-book/service"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/reflection"
)

func loadTLSCredentials() (credentials.TransportCredentials, error) {
	// Load server certificate & key
	serverCert, err := tls.LoadX509KeyPair(
		"cert/server-cert.pem",
		"cert/server-key.pem",
	)
	if err != nil {
		return nil, err
	}

	// Load CA certificate
	pemServerCA, err := os.ReadFile("cert/ca.pem")
	if err != nil {
		return nil, err
	}

	certPool := x509.NewCertPool()
	if !certPool.AppendCertsFromPEM(pemServerCA) {
		return nil, err
	}

	// TLS configuration
	config := &tls.Config{
		Certificates: []tls.Certificate{serverCert},
		ClientAuth:   tls.NoClientCert, // or tls.RequireAndVerifyClientCert
		ClientCAs:    certPool,
	}

	return credentials.NewTLS(config), nil
}

func main() {
	// Create TCP listenerx
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("cannot listen: %v", err)
	}

	accessibleRoles := map[string][]string{
		"/processor.LaptopService/CreateLaptop": {"admin"},
		"/processor.LaptopService/RateLaptop":   {"user", "admin"},
		"/processor.LaptopService/UploadImage":  {"admin"},
	}

	// Init store + service
	store := service.NewInMemoryLaptopStore()
	imageStore, err := service.NewDiskImageStore("images")
	if err != nil {
		log.Fatal(err)
	}
	ratingStore := service.NewInMemoryRatingStore()
	laptopServer := service.NewLaptopServer(store, imageStore, ratingStore)

	userStore := service.NewInMemoryUserStore()
	if err := service.SeedUsers(userStore); err != nil {
		log.Fatal(err)
	}
	jwtManager := service.NewJWTManager("secret-key", time.Hour)
	authServer := service.NewAuthServer(userStore, jwtManager)

	authInterceptor := service.NewAuthInterceptor(jwtManager, accessibleRoles)

	tlsCreds, err := loadTLSCredentials()
	if err != nil {
		log.Fatalf("cannot load TLS credentials: %v", err)
	}

	// Create gRPC server
	// Order matters: Logging first, Auth second
	grpcServer := grpc.NewServer(
		grpc.Creds(tlsCreds),
		grpc.ChainStreamInterceptor(
			interceptor.StreamLoggingInterceptor,
			interceptor.StreamMessageInterceptor,
			//interceptor.StreamAuthInterceptor,
		),
		grpc.ChainUnaryInterceptor(
			interceptor.UnaryLoggingInterceptor,
			authInterceptor.Unary(),
			//interceptor.UnaryAuthInterceptor,
		),
	)

	// Register service
	pb.RegisterAuthServiceServer(grpcServer, authServer)
	pb.RegisterLaptopServiceServer(grpcServer, laptopServer)

	// ✅ Enable gRPC reflection
	reflection.Register(grpcServer)

	log.Println("🚀 gRPC server listening on :50051")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("cannot serve: %v", err)
	}
}
