// pc-book/service/laptop_store.go
package service

import (
	"errors"
	"fmt"
	"sync"

	"github.com/jinzhu/copier"
	pb "github.com/thinhnguyen/pc-book/pb"
)

// LaptopStore defines storage behavior
type LaptopStore interface {
	Save(laptop *pb.Laptop) error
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
