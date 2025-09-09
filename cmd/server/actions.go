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

// func (s *server) ViewTask(ctx context.Context, req *pb.ViewTaskRequest) (*pb.ViewTaskResponse, error){

// }

// func (s *server) ListTasks(ctx context.Context, req *pb.ListTasksRequest) (*pb.ListTasksResponse, error){

// }

// func (s *server) MarkComplete(ctx context.Context, req *pb.MarkCompleteRequest) (*pb.MarkCompleteResponse, error){

// }

// func (s *server) EditTask(ctx context.Context, req *pb.EditTaskRequest) (*pb.EditTaskResponse, error){

// }

// func (s *server) DeleteTask(ctx context.Context, req *pb.DeleteTaskRequest) (*pb.DeleteTaskResponse, error){

// }
