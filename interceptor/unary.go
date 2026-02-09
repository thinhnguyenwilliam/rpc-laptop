// pc-book/interceptor/unary.go
package interceptor

import (
	"context"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func UnaryAuthInterceptor(
	ctx context.Context,
	req interface{},
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (interface{}, error) {

	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing metadata")
	}

	keys := md.Get("x-api-key")
	if len(keys) == 0 || keys[0] != "secret123" {
		return nil, status.Error(codes.PermissionDenied, "invalid api key")
	}

	return handler(ctx, req)
}

func UnaryLoggingInterceptor(
	ctx context.Context,
	req interface{},
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (interface{}, error) {

	start := time.Now()

	log.Printf("➡️ Unary RPC: %s", info.FullMethod)

	// call actual handler
	resp, err := handler(ctx, req)

	duration := time.Since(start)

	if err != nil {
		st, _ := status.FromError(err)
		log.Printf("❌ RPC %s failed: %s (%v)", info.FullMethod, st.Message(), duration)
		return nil, err
	}

	log.Printf("✅ RPC %s completed in %v", info.FullMethod, duration)
	return resp, nil
}
