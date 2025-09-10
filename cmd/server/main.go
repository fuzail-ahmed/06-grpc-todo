package main

import (
	"context"
	"log"
	"net"
	"os"

	conn "github.com/fuzail-ahmed/06-grpc-todo/pkg/dbconn"
	pb "github.com/fuzail-ahmed/06-grpc-todo/proto"
	"google.golang.org/grpc"
)

const (
	PORT = ":50051"
)

func main() {
	listener, err := net.Listen("tcp", PORT)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	log.Println("listener:", listener)

	ctx := context.Background()
	pool, err := conn.NewPool(ctx, conn.Config{DSN: os.Getenv("DATABASE_URL")})
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer pool.Close()
	log.Println("pool: ", pool)

	s := grpc.NewServer()
	pb.RegisterTodoServiceServer(s, &server{})
	log.Println("grpc server listening on ", PORT)
	if err := s.Serve(listener); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
