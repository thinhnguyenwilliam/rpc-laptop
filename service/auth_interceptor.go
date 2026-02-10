// pc-book\service\auth_interceptor.go
package service

import (
	"context"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type AuthInterceptor struct {
	jwtManager      *JWTManager
	accessibleRoles map[string][]string
}

func NewAuthInterceptor(
	jwtManager *JWTManager,
	accessibleRoles map[string][]string,
) *AuthInterceptor {
	return &AuthInterceptor{
		jwtManager:      jwtManager,
		accessibleRoles: accessibleRoles,
	}
}

func (interceptor *AuthInterceptor) Unary() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {

		// 1️⃣ Check if RPC requires authentication
		allowedRoles, ok := interceptor.accessibleRoles[info.FullMethod]
		if !ok {
			// Public RPC → no auth needed
			return handler(ctx, req)
		}

		// 2️⃣ Get metadata
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "metadata is not provided")
		}

		// 3️⃣ Get authorization header
		values := md["authorization"]
		if len(values) == 0 {
			return nil, status.Error(codes.Unauthenticated, "authorization token not provided")
		}

		// 4️⃣ Parse Bearer token
		token := values[0]
		if !strings.HasPrefix(token, "Bearer ") {
			return nil, status.Error(codes.Unauthenticated, "invalid authorization format")
		}

		accessToken := strings.TrimPrefix(token, "Bearer ")

		// 5️⃣ Verify JWT
		claims, err := interceptor.jwtManager.Verify(accessToken)
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, err.Error())
		}

		// 6️⃣ Check role
		for _, role := range allowedRoles {
			if claims.Role == role {
				return handler(ctx, req)
			}
		}

		return nil, status.Error(codes.PermissionDenied, "permission denied")
	}
}

func (interceptor *AuthInterceptor) Stream() grpc.StreamServerInterceptor {
	return func(
		srv interface{},
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {

		// 1️⃣ Check if RPC requires authentication
		allowedRoles, ok := interceptor.accessibleRoles[info.FullMethod]
		if !ok {
			// Public stream → no auth needed
			return handler(srv, ss)
		}

		// 2️⃣ Get metadata
		md, ok := metadata.FromIncomingContext(ss.Context())
		if !ok {
			return status.Error(codes.Unauthenticated, "metadata is not provided")
		}

		// 3️⃣ Get authorization header
		values := md["authorization"]
		if len(values) == 0 {
			return status.Error(codes.Unauthenticated, "authorization token not provided")
		}

		// 4️⃣ Parse Bearer token
		token := values[0]
		if !strings.HasPrefix(token, "Bearer ") {
			return status.Error(codes.Unauthenticated, "invalid authorization format")
		}

		accessToken := strings.TrimPrefix(token, "Bearer ")

		// 5️⃣ Verify JWT
		claims, err := interceptor.jwtManager.Verify(accessToken)
		if err != nil {
			return status.Error(codes.Unauthenticated, err.Error())
		}

		// 6️⃣ Check role
		for _, role := range allowedRoles {
			if claims.Role == role {
				return handler(srv, ss)
			}
		}

		return status.Error(codes.PermissionDenied, "permission denied")
	}
}
