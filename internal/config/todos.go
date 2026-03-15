package config

import (
	"log"
	"net"

	"github.com/HabibElias/todo_grpc/internal/application/services"
	repositories "github.com/HabibElias/todo_grpc/internal/domain/repositories/gorm"
	database "github.com/HabibElias/todo_grpc/internal/infrastructure"
	grpc_handlers "github.com/HabibElias/todo_grpc/internal/presentation/grpc/handlers"
	pb "github.com/HabibElias/todo_grpc/proto/pb/proto"
	"google.golang.org/grpc"
)

func SetupTodosService(cfg Config) {
	lis, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()

	todoRepo := repositories.NewTodoRepository(database.DB)

	todoService := services.NewTodoService(todoRepo)

	handler := grpc_handlers.NewTodoGRPCHandler(*todoService)

	pb.RegisterTodoServiceServer(grpcServer, handler)

	log.Println("Todo gRPC service running on: ", cfg.GRPCPort)

	// http servers

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
