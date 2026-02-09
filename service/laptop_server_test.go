// pc-book/service/laptop_server_test.go
package service_test

import (
	"context"
	"io"
	"net"
	"os"
	"testing"

	"github.com/google/uuid"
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

func TestUploadImage(t *testing.T) {
	t.Parallel()

	// 🔹 temp dir for image store
	imageDir := t.TempDir()

	laptopStore := service.NewInMemoryLaptopStore()
	imageStore, err := service.NewDiskImageStore(imageDir)
	require.NoError(t, err)

	server := service.NewLaptopServer(laptopStore, imageStore, nil)

	// 🔹 start gRPC server
	listener := bufconn.Listen(bufSize)
	grpcServer := grpc.NewServer()
	pb.RegisterLaptopServiceServer(grpcServer, server)

	go grpcServer.Serve(listener)
	defer grpcServer.Stop()

	// 🔹 client connection
	ctx := context.Background()
	conn, err := grpc.DialContext(
		ctx,
		"bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
			return listener.Dial()
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	require.NoError(t, err)
	defer conn.Close()

	client := pb.NewLaptopServiceClient(conn)

	// 🔹 create laptop
	laptop := sample.NewLaptop()
	createRes, err := client.CreateLaptop(ctx, &pb.CreateLaptopRequest{
		Laptop: laptop,
	})
	require.NoError(t, err)

	laptopID := createRes.Id
	require.NotEmpty(t, laptopID)

	// 🔹 upload image
	stream, err := client.UploadImage(ctx)
	require.NoError(t, err)

	imagePath := "../testdata/laptop.jpg"
	file, err := os.Open(imagePath)
	require.NoError(t, err)
	defer file.Close()

	// send image info
	infoReq := &pb.UploadImageRequest{
		Data: &pb.UploadImageRequest_Info{
			Info: &pb.ImageInfo{
				LaptopId:  laptopID,
				ImageType: "test-image",
			},
		},
	}
	err = stream.Send(infoReq)
	require.NoError(t, err)

	// send chunks
	buffer := make([]byte, 1024)
	var sentSize uint32

	for {
		n, err := file.Read(buffer)
		if err == io.EOF {
			break
		}
		require.NoError(t, err)

		sentSize += uint32(n)

		req := &pb.UploadImageRequest{
			Data: &pb.UploadImageRequest_ChunkData{
				ChunkData: buffer[:n],
			},
		}
		err = stream.Send(req)
		require.NoError(t, err)
	}

	// receive response
	res, err := stream.CloseAndRecv()
	require.NoError(t, err)

	require.Equal(t, sentSize, res.Size)
}

func TestCreateLaptop(t *testing.T) {
	t.Parallel()

	laptop := sample.NewLaptop()

	testCases := []struct {
		name   string
		laptop *pb.Laptop
		store  service.LaptopStore
		code   codes.Code
	}{
		{
			name:   "success",
			laptop: sample.NewLaptop(),
			store:  service.NewInMemoryLaptopStore(),
			code:   codes.OK,
		},
		{
			name:   "already exists",
			laptop: laptop,
			store: func() service.LaptopStore {
				store := service.NewInMemoryLaptopStore()
				_ = store.Save(laptop) // SAME instance, SAME ID ✅
				return store
			}(),
			code: codes.AlreadyExists,
		},
		{
			name: "invalid uuid",
			laptop: func() *pb.Laptop {
				l := sample.NewLaptop()
				l.Id = "invalid-uuid"
				return l
			}(),
			store: service.NewInMemoryLaptopStore(),
			code:  codes.InvalidArgument,
		},
		{
			name:   "missing laptop",
			laptop: nil,
			store:  service.NewInMemoryLaptopStore(),
			code:   codes.InvalidArgument,
		},
	}

	for _, tc := range testCases {
		tc := tc // capture range variable
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			server := service.NewLaptopServer(tc.store, nil, nil)

			req := &pb.CreateLaptopRequest{
				Laptop: tc.laptop,
			}

			res, err := server.CreateLaptop(context.Background(), req)

			if tc.code == codes.OK {
				require.NoError(t, err)
				require.NotNil(t, res)
				_, err := uuid.Parse(res.Id)
				require.NoError(t, err)
			} else {
				require.Error(t, err)
				st, ok := status.FromError(err)
				require.True(t, ok)
				require.Equal(t, tc.code, st.Code())
			}
		})
	}
}
