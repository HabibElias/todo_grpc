package router

import (
	"github.com/HabibElias/todo_grpc/internal/presentation/http/handlers"
	pb "github.com/HabibElias/todo_grpc/proto/pb/proto"
	"github.com/gofiber/fiber/v2"
)

func SetupTodoRoutes(router *fiber.App, grpcClient pb.TodoServiceClient) {
	handler := handlers.NewTodoHandler(grpcClient)

	todo := router.Group("/todos")

	todo.Post("/", handler.CreateTodo)
	todo.Get("/", handler.ListTodos)
}
