package handlers

import (
	"context"

	"github.com/HabibElias/todo_grpc/internal/application/dto"
	"github.com/HabibElias/todo_grpc/internal/infrastructure/validator"
	"github.com/HabibElias/todo_grpc/internal/presentation/http/response"
	pb "github.com/HabibElias/todo_grpc/proto/pb/proto"
	"github.com/gofiber/fiber/v2"
)

type TodoHandler struct {
	grpcClient pb.TodoServiceClient
}

// Constructor
func NewTodoHandler(client pb.TodoServiceClient) *TodoHandler {
	return &TodoHandler{grpcClient: client}
}

// CreateTodo via gRPC
func (h *TodoHandler) CreateTodo(c *fiber.Ctx) error {
	var req dto.CreateTodoRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid request", err)
	}

	if err := validator.Validate(req); err != nil {
		return response.BadRequest(c, "invalid request", err)
	}

	// Call gRPC service
	resp, err := h.grpcClient.CreateTodo(context.Background(), &pb.CreateTodoRequest{
		Title: req.Title,
	})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return response.Created(c, resp, "Created Successfully")
}

// ListTodos via gRPC
func (h *TodoHandler) ListTodos(c *fiber.Ctx) error {
	resp, err := h.grpcClient.ListTodos(context.Background(), &pb.ListTodosRequest{})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return response.OK(c, resp)
}
