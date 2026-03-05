package server

import (
	"log"
	"net"
	"os"

	"crud-grpc-gorm/internal/handler"
	proto "crud-grpc-gorm/proto/user"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"gorm.io/gorm"
)

type GRPCServer struct {
	db          *gorm.DB
	userHandler *handler.UserHandler
}

func NewGRPCServer(db *gorm.DB, userHandler *handler.UserHandler) *GRPCServer {
	return &GRPCServer{
		db:          db,
		userHandler: userHandler,
	}
}

func (s *GRPCServer) DB() *gorm.DB {
	return s.db
}

func (s *GRPCServer) Start() error {
	port := os.Getenv("GRPC_PORT")
	if port == "" {
		port = "50051"
	}
	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return err
	}

	grpcServer := grpc.NewServer()

	proto.RegisterUserServiceServer(grpcServer, s.userHandler)
	reflection.Register(grpcServer)

	log.Println("Server running on :" + port)
	return grpcServer.Serve(lis)
}
