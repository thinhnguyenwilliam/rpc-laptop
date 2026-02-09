// pc-book/service/laptop_server.go
package service

import (
	"context"

	"github.com/google/uuid"
	pb "github.com/thinhnguyen/pc-book/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// LaptopServer implements pb.LaptopServiceServer
type LaptopServer struct {
	pb.UnimplementedLaptopServiceServer
	Store LaptopStore
}

// NewLaptopServer creates a new LaptopServer
func NewLaptopServer(store LaptopStore) *LaptopServer {
	return &LaptopServer{
		Store: store,
	}
}

// CreateLaptop creates a new laptop
func (s *LaptopServer) CreateLaptop(
	ctx context.Context,
	req *pb.CreateLaptopRequest,
) (*pb.CreateLaptopResponse, error) {

	// ⛔ client canceled or timeout
	if err := ctx.Err(); err != nil {
		if err == context.DeadlineExceeded {
			return nil, status.Error(codes.DeadlineExceeded, "deadline exceeded")
		}
		if err == context.Canceled {
			return nil, status.Error(codes.Canceled, "request canceled")
		}
	}

	laptop := req.GetLaptop()
	if laptop == nil {
		return nil, status.Error(codes.InvalidArgument, "laptop is required")
	}

	// validate ID
	if laptop.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "laptop ID is required")
	}

	if _, err := uuid.Parse(laptop.Id); err != nil {
		return nil, status.Error(codes.InvalidArgument, "laptop ID must be a valid UUID")
	}

	// save to store
	err := s.Store.Save(laptop)
	if err != nil {
		if err == ErrAlreadyExists {
			return nil, status.Errorf(
				codes.AlreadyExists,
				"laptop %s already exists",
				laptop.Id,
			)
		}
		return nil, status.Errorf(codes.Internal, "cannot save laptop: %v", err)
	}

	return &pb.CreateLaptopResponse{
		Id: laptop.Id,
	}, nil
}
