// pc-book\service\image_store.go
package service

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/google/uuid"
)

// Image represents stored image metadata
type Image struct {
	ID       string
	LaptopID string
	Type     string
	Path     string
}

// ImageStore defines image storage behavior
type ImageStore interface {
	Save(laptopID string, imageType string, data []byte) (string, error)
}

// DiskImageStore stores images on disk
type DiskImageStore struct {
	mutex       sync.RWMutex
	imageFolder string
	images      map[string]*Image
}

// Errors
var ErrImageAlreadyExists = errors.New("image already exists")

// NewDiskImageStore creates a disk-based image store
func NewDiskImageStore(imageFolder string) (*DiskImageStore, error) {
	if err := os.MkdirAll(imageFolder, os.ModePerm); err != nil {
		return nil, fmt.Errorf("cannot create image folder: %w", err)
	}

	return &DiskImageStore{
		imageFolder: imageFolder,
		images:      make(map[string]*Image),
	}, nil
}

// Save stores image data on disk
func (store *DiskImageStore) Save(
	laptopID string,
	imageType string,
	data []byte,
) (string, error) {

	store.mutex.Lock()
	defer store.mutex.Unlock()

	imageID := uuid.New().String()
	fileName := fmt.Sprintf("%s.%s", imageID, imageType)
	filePath := filepath.Join(store.imageFolder, fileName)

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return "", fmt.Errorf("cannot write image file: %w", err)
	}

	store.images[imageID] = &Image{
		ID:       imageID,
		LaptopID: laptopID,
		Type:     imageType,
		Path:     filePath,
	}

	return imageID, nil
}
