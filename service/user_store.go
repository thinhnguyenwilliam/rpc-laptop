// pc-book/service/user_store.go
package service

import (
	"sync"
)

type UserStore interface {
	Save(user *User) error
	Find(username string) (*User, error)
}

// In-memory implementation of UserStore
type InMemoryUserStore struct {
	mutex sync.RWMutex
	users map[string]*User
}

// Constructor
func NewInMemoryUserStore() *InMemoryUserStore {
	return &InMemoryUserStore{
		users: make(map[string]*User),
	}
}

// Save a user into the store
func (store *InMemoryUserStore) Save(user *User) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	store.users[user.Username] = user.Clone()
	return nil
}

// Find a user by username
func (store *InMemoryUserStore) Find(username string) (*User, error) {
	store.mutex.RLock()
	defer store.mutex.RUnlock()

	user, ok := store.users[username]
	if !ok {
		return nil, ErrIncorrectUser
	}

	return user.Clone(), nil
}
