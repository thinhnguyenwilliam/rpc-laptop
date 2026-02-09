// pc-book/service/rating_store.go

package service

import "sync"

// RatingStore defines rating storage behavior
type RatingStore interface {
	Add(laptopID string, score float64) (*Rating, error)
}

// Rating holds aggregated rating info
type Rating struct {
	Count int32
	Sum   float64
}

// InMemoryRatingStore stores ratings in memory
type InMemoryRatingStore struct {
	mutex  sync.RWMutex
	rating map[string]*Rating
}

// NewInMemoryRatingStore creates a new store
func NewInMemoryRatingStore() *InMemoryRatingStore {
	return &InMemoryRatingStore{
		rating: make(map[string]*Rating),
	}
}

// Add adds a score for a laptop and returns updated rating
func (s *InMemoryRatingStore) Add(
	laptopID string,
	score float64,
) (*Rating, error) {

	s.mutex.Lock()
	defer s.mutex.Unlock()

	r, ok := s.rating[laptopID]
	if !ok {
		r = &Rating{}
		s.rating[laptopID] = r
	}

	r.Count++
	r.Sum += score

	return r, nil
}
