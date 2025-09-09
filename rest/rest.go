package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/fuzail-ahmed/06-grpc-todo/proto"
)

const (
	GRPC_ADDRESS = "localhost:50051"
	REST_ADDRESS = ":8080"
)

type addRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}
type addResponse struct {
	Status  int32  `json:"status"`
	Message string `json:"message"`
}

func main() {
	// create connection to grpc server
	client, err := grpc.NewClient(GRPC_ADDRESS, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(err)
	}

	defer client.Close()

	gRPCClient := pb.NewTodoServiceClient(client)
	http.HandleFunc("/add-task", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "only post method allowed", http.StatusMethodNotAllowed)
		}

		// gRPCClient.AddTask(context.Background())
		var req addRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		grpcReq := &pb.AddTaskRequest{Title: req.Title, Description: req.Description}
		grpcResp, err := gRPCClient.AddTask(ctx, grpcReq)
		if err != nil {
			http.Error(w, "gRPC error:"+err.Error(), http.StatusBadRequest)
			return
		}

		resp := &addResponse{
			Status:  http.StatusOK,
			Message: fmt.Sprintf("%d, %s", grpcResp.GetStatus(), grpcResp.GetMessage()),
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})

	log.Printf("REST server listening on %s, proxying to gRPC %s", REST_ADDRESS, GRPC_ADDRESS)
	if err := http.ListenAndServe(REST_ADDRESS, nil); err != nil {
		log.Fatalf("REST server failed: %v", err)
	}
}
