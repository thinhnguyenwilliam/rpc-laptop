// pc-book/service/laptop_store.go
package service

import (
	"errors"
	"fmt"
	"log"
	"sync"

	"github.com/jinzhu/copier"
	pb "github.com/thinhnguyen/pc-book/pb"
	"gorm.io/gorm"
)

// LaptopStore defines storage behavior
type LaptopStore interface {
	Save(laptop *pb.Laptop) error
	Find(id string) (*pb.Laptop, error)
	Search(
		filter *pb.Filter,
		found func(laptop *pb.Laptop) error,
	) error
}

type DBLaptopStore struct {
	db *gorm.DB
}

func NewDBLaptopStore(db *gorm.DB) *DBLaptopStore {
	return &DBLaptopStore{db: db}
}

// ErrAlreadyExists is returned when laptop ID already exists
var ErrAlreadyExists = errors.New("laptop already exists")

// InMemoryLaptopStore stores laptops in memory
type InMemoryLaptopStore struct {
	mutex sync.RWMutex
	data  map[string]*pb.Laptop
}

// NewInMemoryLaptopStore creates a new in-memory store
func NewInMemoryLaptopStore() *InMemoryLaptopStore {
	return &InMemoryLaptopStore{
		data: make(map[string]*pb.Laptop),
	}
}

func (store *InMemoryLaptopStore) Find(id string) (*pb.Laptop, error) {
	store.mutex.RLock()
	defer store.mutex.RUnlock()

	laptop := store.data[id]
	if laptop == nil {
		return nil, nil
	}

	// Deep copy
	other := &pb.Laptop{}
	if err := copier.Copy(other, laptop); err != nil {
		return nil, fmt.Errorf("cannot copy laptop: %w", err)
	}

	return other, nil
}

func (store *InMemoryLaptopStore) Search(
	filter *pb.Filter,
	found func(laptop *pb.Laptop) error,
) error {
	store.mutex.RLock()
	defer store.mutex.RUnlock()

	for _, laptop := range store.data {
		// Apply filter
		if !isQualified(laptop, filter) {
			continue
		}

		// Deep copy before returning
		other := &pb.Laptop{}
		if err := copier.Copy(other, laptop); err != nil {
			return fmt.Errorf("cannot copy laptop: %w", err)
		}

		// Send result to caller (usually gRPC stream)
		if err := found(other); err != nil {
			return err
		}
	}

	return nil
}
func isQualified(laptop *pb.Laptop, filter *pb.Filter) bool {
	if filter == nil {
		return true
	}

	// Max price
	if filter.MaxPriceUsd > 0 && laptop.PriceUsd > filter.MaxPriceUsd {
		return false
	}

	// CPU cores
	if filter.MinCpuCores > 0 &&
		laptop.Cpu.NumberCores < filter.MinCpuCores {
		return false
	}

	// CPU frequency
	if filter.MinCpuGhz > 0 &&
		laptop.Cpu.MinGhz < filter.MinCpuGhz {
		return false
	}

	// RAM
	if filter.MinRam != nil {
		laptopRam := laptop.Ram.Value
		filterRam := filter.MinRam.Value

		if laptopRam < filterRam {
			return false
		}
	}

	return true
}

// SearchLaptop streams laptops that match the filter
func (server *LaptopServer) SearchLaptop(
	req *pb.SearchLaptopRequest,
	stream pb.LaptopService_SearchLaptopServer,
) error {

	filter := req.GetFilter()
	log.Printf("search laptop with filter: %+v", filter)

	// Call Store.Search and stream results
	err := server.store.Search(filter, func(laptop *pb.Laptop) error {
		// Stop early if client cancels request
		if err := stream.Context().Err(); err != nil {
			return err
		}

		res := &pb.SearchLaptopResponse{
			Laptop: laptop,
		}

		return stream.Send(res)
	})

	return err
}

// Save saves a laptop into memory
func (store *InMemoryLaptopStore) Save(laptop *pb.Laptop) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	if store.data[laptop.Id] != nil {
		return ErrAlreadyExists
	}

	// deep copy (VERY important in gRPC servers)
	other := &pb.Laptop{}
	if err := copier.Copy(other, laptop); err != nil {
		return fmt.Errorf("cannot copy laptop: %w", err)
	}

	store.data[other.Id] = other
	return nil
}
