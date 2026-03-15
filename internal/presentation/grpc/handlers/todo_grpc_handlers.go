package grpc_handlers

import (
	"context"

	"github.com/HabibElias/todo_grpc/internal/application/services"
	"github.com/HabibElias/todo_grpc/internal/domain/entities"
	pb "github.com/HabibElias/todo_grpc/proto/pb/proto"
)

type TodoGRPCHandler struct {
	pb.UnimplementedTodoServiceServer
	service services.TodoService
}

func NewTodoGRPCHandler(service services.TodoService) *TodoGRPCHandler {
	return &TodoGRPCHandler{
		service: service,
	}
}

func (h *TodoGRPCHandler) CreateTodo(ctx context.Context, req *pb.CreateTodoRequest) (*pb.Todo, error) {
	todo := entities.Todo{
		Title:       req.Title,
		Description: req.Description,
	}

	err := h.service.CreateTodo(&todo)
	if err != nil {
		return nil, err
	}

	return &pb.Todo{
		Id:          todo.Id.String(),
		Title:       todo.Title,
		Description: todo.Description,
		IsComplete:  todo.IsComplete,
	}, nil
}

func (h *TodoGRPCHandler) ListTodos(ctx context.Context, req *pb.ListTodosRequest) (*pb.ListTodosResponse, error) {
	page := req.Page
	if page < 1 {
		page = 1
	}
	limit := req.Limit
	if limit < 1 {
		limit = 10
	}

	todos, total, err := h.service.GetTodosPaginated(page, limit)
	if err != nil {
		return &pb.ListTodosResponse{
			Success: false,
			Message: err.Error(),
		}, err
	}

	var pbTodos []*pb.Todo
	for _, t := range *todos {
		pbTodos = append(pbTodos, &pb.Todo{
			Id:          t.Id.String(),
			Title:       t.Title,
			Description: t.Description,
			IsComplete:  t.IsComplete,
		})
	}

	return &pb.ListTodosResponse{
		Success: true,
		Message: "Todos fetched successfully",
		Page:    page,
		Total:   int32(total),
		Data:    pbTodos,
	}, nil
}
