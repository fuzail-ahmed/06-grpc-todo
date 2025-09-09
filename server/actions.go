package main

import (
	"context"
	"fmt"

	pb "github.com/fuzail-ahmed/06-grpc-todo/proto"
)

// Server implementation
type server struct {
	pb.UnimplementedTodoServiceServer
}

func (s *server) AddTask(ctx context.Context, req *pb.AddTaskRequest) (*pb.AddTaskResponse, error) {
	t := req.Title
	d := req.Description

	return &pb.AddTaskResponse{
		Status:  200,
		Message: fmt.Sprintf("%s, %s", t, d),
	}, nil
}
