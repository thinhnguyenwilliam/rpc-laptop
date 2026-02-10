// pc-book/client/auth_interceptor.go
package client

import (
	"context"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type AuthInterceptor struct {
	authClient  *AuthClient
	authMethods map[string]bool

	mu          sync.RWMutex
	accessToken string
}

func NewAuthInterceptor(
	authClient *AuthClient,
	authMethods map[string]bool,
	refreshDuration time.Duration,
) (*AuthInterceptor, error) {

	interceptor := &AuthInterceptor{
		authClient:  authClient,
		authMethods: authMethods,
	}

	if err := interceptor.scheduleRefreshToken(refreshDuration); err != nil {
		return nil, err
	}

	return interceptor, nil
}

func (i *AuthInterceptor) refreshToken() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	token, err := i.authClient.Login(ctx)
	if err != nil {
		return err
	}

	i.mu.Lock()
	i.accessToken = token
	i.mu.Unlock()

	return nil
}

func (i *AuthInterceptor) scheduleRefreshToken(refreshDuration time.Duration) error {
	if err := i.refreshToken(); err != nil {
		return err
	}

	go func() {
		wait := refreshDuration
		for {
			time.Sleep(wait)

			err := i.refreshToken()
			if err != nil {
				wait = time.Second // retry fast on failure
			} else {
				wait = refreshDuration
			}
		}
	}()

	return nil
}
func (i *AuthInterceptor) Unary() grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		method string,
		req, reply interface{},
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {

		if i.authMethods[method] {
			i.mu.RLock()
			token := i.accessToken
			i.mu.RUnlock()

			ctx = metadata.AppendToOutgoingContext(
				ctx,
				"authorization",
				"Bearer "+token,
			)
		}

		return invoker(ctx, method, req, reply, cc, opts...)
	}
}
func (i *AuthInterceptor) Stream() grpc.StreamClientInterceptor {
	return func(
		ctx context.Context,
		desc *grpc.StreamDesc,
		cc *grpc.ClientConn,
		method string,
		streamer grpc.Streamer,
		opts ...grpc.CallOption,
	) (grpc.ClientStream, error) {

		if i.authMethods[method] {
			i.mu.RLock()
			token := i.accessToken
			i.mu.RUnlock()

			ctx = metadata.AppendToOutgoingContext(
				ctx,
				"authorization",
				"Bearer "+token,
			)
		}

		return streamer(ctx, desc, cc, method, opts...)
	}
}
