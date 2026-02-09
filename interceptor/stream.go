// pc-book/interceptor/stream.go
package interceptor

import (
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func StreamLoggingInterceptor(
	srv interface{},
	ss grpc.ServerStream,
	info *grpc.StreamServerInfo,
	handler grpc.StreamHandler,
) error {

	log.Println("➡️ Stream call:", info.FullMethod)

	err := handler(srv, ss)

	if err != nil {
		log.Println("❌ Stream error:", err)
		return err
	}

	log.Println("✅ Stream finished:", info.FullMethod)
	return nil
}

type wrappedStream struct {
	grpc.ServerStream
}

func (w *wrappedStream) RecvMsg(m interface{}) error {
	log.Println("📥 Recv message")
	return w.ServerStream.RecvMsg(m)
}

func (w *wrappedStream) SendMsg(m interface{}) error {
	log.Println("📤 Send message")
	return w.ServerStream.SendMsg(m)
}

func StreamMessageInterceptor(
	srv interface{},
	ss grpc.ServerStream,
	info *grpc.StreamServerInfo,
	handler grpc.StreamHandler,
) error {

	log.Println("➡️ Stream:", info.FullMethod)

	wrapped := &wrappedStream{ServerStream: ss}

	return handler(srv, wrapped)
}

func StreamAuthInterceptor(
	srv interface{},
	ss grpc.ServerStream,
	info *grpc.StreamServerInfo,
	handler grpc.StreamHandler,
) error {

	md, ok := metadata.FromIncomingContext(ss.Context())
	if !ok {
		return status.Error(codes.Unauthenticated, "missing metadata")
	}

	keys := md.Get("x-api-key")
	if len(keys) == 0 || keys[0] != "secret123" {
		return status.Error(codes.PermissionDenied, "invalid api key")
	}

	return handler(srv, ss)
}
