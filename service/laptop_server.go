// pc-book/service/laptop_server.go
package service

import (
	"context"
	"io"

	"github.com/google/uuid"
	pb "github.com/thinhnguyen/pc-book/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// LaptopServer implements pb.LaptopServiceServer
type LaptopServer struct {
	pb.UnimplementedLaptopServiceServer
	store      LaptopStore
	imageStore ImageStore
}

// NewLaptopServer creates a new LaptopServer
func NewLaptopServer(store LaptopStore, imageStore ImageStore) *LaptopServer {
	return &LaptopServer{
		store:      store,
		imageStore: imageStore,
	}
}

var (
	imageData []byte
	imageInfo *pb.ImageInfo
)

func (server *LaptopServer) UploadImage(
	stream pb.LaptopService_UploadImageServer,
) error {

	for {
		req, err := stream.Recv()
		if err == io.EOF {
			// client finished sending
			break
		}
		if err != nil {
			return status.Errorf(codes.Unknown, "cannot receive stream: %v", err)
		}

		switch data := req.Data.(type) {

		case *pb.UploadImageRequest_Info:
			imageInfo = data.Info
			if imageInfo.GetLaptopId() == "" {
				return status.Error(codes.InvalidArgument, "laptop_id is required")
			}

		case *pb.UploadImageRequest_ChunkData:
			imageData = append(imageData, data.ChunkData...)

		default:
			return status.Error(codes.InvalidArgument, "unknown data type")
		}
	}

	if imageInfo == nil {
		return status.Error(codes.InvalidArgument, "image info not provided")
	}

	// Save image to disk
	imageID, err := server.imageStore.Save(
		imageInfo.LaptopId,
		imageInfo.ImageType,
		imageData,
	)
	if err != nil {
		return status.Errorf(codes.Internal, "cannot save image: %v", err)
	}

	res := &pb.UploadImageResponse{
		Id:   imageID,
		Size: uint32(len(imageData)),
	}

	return stream.SendAndClose(res)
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
	err := s.store.Save(laptop)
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
