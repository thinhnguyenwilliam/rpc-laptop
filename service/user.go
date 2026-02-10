// pc-book/service/user.go
package service

import (
	"errors"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// Common auth error
var ErrIncorrectUser = errors.New("incorrect username or password")

type User struct {
	Username       string
	HashedPassword string
	Role           string
}

// Clone returns a copy of the user
// Useful to avoid exposing internal data or mutating the original user
func (user *User) Clone() *User {
	return &User{
		Username:       user.Username,
		HashedPassword: user.HashedPassword,
		Role:           user.Role,
	}
}

// Constructor: create a new user and hash the password
func NewUser(username, password, role string) (*User, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return nil, err
	}

	return &User{
		Username:       username,
		HashedPassword: string(hashedPassword),
		Role:           role,
	}, nil
}

// Check if the given password is correct
func (user *User) IsCorrectPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword(
		[]byte(user.HashedPassword),
		[]byte(password),
	)
	return err == nil
}

func createRandomUser(role string) (*User, error) {
	username := uuid.NewString()
	password := "password123" // test password

	return NewUser(username, password, role)
}

func SeedUsers(userStore UserStore) error {
	// Fixed users (easy login)
	admin, err := NewUser("admin", "admin123", "admin")
	if err != nil {
		return err
	}

	user, err := NewUser("user", "user123", "user")
	if err != nil {
		return err
	}

	if err := userStore.Save(admin); err != nil {
		return err
	}
	if err := userStore.Save(user); err != nil {
		return err
	}

	// Random users
	for i := 0; i < 5; i++ {
		randomUser, err := createRandomUser("user")
		if err != nil {
			return err
		}
		userStore.Save(randomUser)
	}

	return nil
}
