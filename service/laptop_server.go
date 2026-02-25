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
	store       LaptopStore
	imageStore  ImageStore
	ratingStore RatingStore
}

// NewLaptopServer creates a new LaptopServer
func NewLaptopServer(store LaptopStore, imageStore ImageStore, ratingStore RatingStore) *LaptopServer {
	return &LaptopServer{
		store:       store,
		imageStore:  imageStore,
		ratingStore: ratingStore,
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

var (
	laptopID string
	count    uint32
	sum      float64
)

// RateLaptop receives a stream of ratings and returns the average
func (s *LaptopServer) RateLaptop(
	stream pb.LaptopService_RateLaptopServer,
) error {

	for {
		req, err := stream.Recv()
		if err != nil {
			return s.handleRateLaptopError(err, laptopID, count, sum, stream)
		}

		if err := validateScore(req.Score); err != nil {
			return err
		}

		if err := validateLaptopID(&laptopID, req.LaptopId); err != nil {
			return err
		}

		rating, err := s.ratingStore.Add(req.LaptopId, req.Score)
		if err != nil {
			return status.Errorf(codes.Internal, "cannot store rating")
		}

		count = uint32(rating.Count)
		sum = rating.Sum
	}
}

func validateScore(score float64) error {
	if score < 0 || score > 5 {
		return status.Errorf(
			codes.InvalidArgument,
			"score must be between 0 and 5",
		)
	}
	return nil
}

func validateLaptopID(current *string, incoming string) error {
	if *current == "" {
		*current = incoming
		return nil
	}
	if *current != incoming {
		return status.Errorf(
			codes.InvalidArgument,
			"cannot rate multiple laptops in one stream",
		)
	}
	return nil
}

func (s *LaptopServer) handleRateLaptopError(
	err error,
	laptopID string,
	count uint32,
	sum float64,
	stream pb.LaptopService_RateLaptopServer,
) error {

	if err != io.EOF {
		return status.Errorf(codes.Internal, "cannot receive rating: %v", err)
	}

	if count == 0 {
		return stream.SendAndClose(&pb.RateLaptopResponse{
			LaptopId:     laptopID,
			RateCount:    0,
			AverageScore: 0,
		})
	}

	return stream.SendAndClose(&pb.RateLaptopResponse{
		LaptopId:     laptopID,
		RateCount:    count,
		AverageScore: sum / float64(count),
	})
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
