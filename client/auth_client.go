// pc-book/client/auth_client.go
package client

import (
	"context"

	pb "github.com/thinhnguyen/pc-book/pb"
)

type AuthClient struct {
	service  pb.AuthServiceClient
	username string
	password string
}

// Constructor
func NewAuthClient(
	service pb.AuthServiceClient,
	username string,
	password string,
) *AuthClient {
	return &AuthClient{
		service:  service,
		username: username,
		password: password,
	}
}

// Login calls AuthService.Login and returns JWT token
func (client *AuthClient) Login(ctx context.Context) (string, error) {
	req := &pb.LoginRequest{
		Username: client.username,
		Password: client.password,
	}

	resp, err := client.service.Login(ctx, req)
	if err != nil {
		return "", err
	}

	return resp.AccessToken, nil
}
