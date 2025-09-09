package main

import (
	"log"
	"net"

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

	s := grpc.NewServer()
	pb.RegisterTodoServiceServer(s, &server{})
	log.Println("grpc server listening on ", PORT)
	if err := s.Serve(listener); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
