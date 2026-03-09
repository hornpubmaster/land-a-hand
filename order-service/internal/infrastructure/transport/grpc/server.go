package grpc

import (
	"context"
	"net"
	orderv1 "order-service/proto/order/v1"

	grpcgo "google.golang.org/grpc"
)

type Server struct {
	listener net.Listener
	server   *grpcgo.Server
	handler  orderv1.OrderServiceServer
}

func NewServer(handler orderv1.OrderServiceServer) *Server {
	return &Server{handler: handler}
}

func (s *Server) Start(ctx context.Context, addr string) error {
	l, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}

	grpcServer := grpcgo.NewServer()
	orderv1.RegisterOrderServiceServer(grpcServer, s.handler)

	s.listener = l
	s.server = grpcServer

	go func() {
		<-ctx.Done()
		_ = s.Stop()
	}()

	go func() {
		_ = grpcServer.Serve(l)
	}()

	return nil
}

func (s *Server) Stop() error {
	if s.server != nil {
		s.server.GracefulStop()
		s.server = nil
	}

	if s.listener != nil {
		err := s.listener.Close()
		s.listener = nil
		return err
	}

	return nil
}
