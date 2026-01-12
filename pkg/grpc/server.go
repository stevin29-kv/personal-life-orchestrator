package grpcutil

import (
	"net"

	"go.uber.org/zap"
	"google.golang.org/grpc"
)

func NewServer(log *zap.Logger) *grpc.Server {
	return grpc.NewServer(
		grpc.UnaryInterceptor(UnaryLoggingInterceptor(log)),
	)
}

func Listen(port string) (net.Listener, error) {
	return net.Listen("tcp", ":"+port)
}
