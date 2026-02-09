// pc-book/service/laptop_client_test.go
package service_test

import (
	"context"
	"log"
	"net"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	pb "github.com/thinhnguyen/pc-book/pb"
	"github.com/thinhnguyen/pc-book/sample"
	"github.com/thinhnguyen/pc-book/service"
)

const bufSize = 1024 * 1024

func startTestLaptopServer(t *testing.T) (*grpc.ClientConn, func()) {
	t.Helper()

	lis := bufconn.Listen(bufSize)
	grpcServer := grpc.NewServer()

	store := service.NewInMemoryLaptopStore()
	imageStore, err := service.NewDiskImageStore("images")
	if err != nil {
		log.Fatal(err)
	}
	ratingStore := service.NewInMemoryRatingStore()
	laptopServer := service.NewLaptopServer(store, imageStore, ratingStore)

	pb.RegisterLaptopServiceServer(grpcServer, laptopServer)

	go func() {
		err := grpcServer.Serve(lis)
		require.NoError(t, err)
	}()

	conn, err := grpc.NewClient(
		"passthrough:///bufnet", // 🔥 THIS IS THE KEY FIX
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
			return lis.Dial()
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	require.NoError(t, err)

	cleanup := func() {
		conn.Close()
		grpcServer.Stop()
	}

	return conn, cleanup
}

func TestClientCreateLaptop(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		setup      func(client pb.LaptopServiceClient) *pb.CreateLaptopRequest
		expectCode codes.Code
	}{
		{
			name: "success",
			setup: func(client pb.LaptopServiceClient) *pb.CreateLaptopRequest {
				laptop := sample.NewLaptop()
				return &pb.CreateLaptopRequest{Laptop: laptop}
			},
			expectCode: codes.OK,
		},
		{
			name: "already exists",
			setup: func(client pb.LaptopServiceClient) *pb.CreateLaptopRequest {
				laptop := sample.NewLaptop()
				req := &pb.CreateLaptopRequest{Laptop: laptop}

				// first call → OK
				_, err := client.CreateLaptop(context.Background(), req)
				require.NoError(t, err)

				// second call → error
				return req
			},
			expectCode: codes.AlreadyExists,
		},
	}

	for _, tc := range tests {
		tc := tc // capture range variable
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			conn, cleanup := startTestLaptopServer(t)
			defer cleanup()

			client := pb.NewLaptopServiceClient(conn)

			req := tc.setup(client)
			resp, err := client.CreateLaptop(context.Background(), req)

			if tc.expectCode == codes.OK {
				require.NoError(t, err)
				require.NotNil(t, resp)
				require.Equal(t, req.Laptop.Id, resp.Id)
			} else {
				require.Error(t, err)
				st, ok := status.FromError(err)
				require.True(t, ok)
				require.Equal(t, tc.expectCode, st.Code())
			}
		})
	}
}
