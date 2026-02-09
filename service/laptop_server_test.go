// pc-book/service/laptop_server_test.go
package service_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/thinhnguyen/pc-book/pb"
	"github.com/thinhnguyen/pc-book/sample"
	"github.com/thinhnguyen/pc-book/service"
)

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

			server := service.NewLaptopServer(tc.store, nil)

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
