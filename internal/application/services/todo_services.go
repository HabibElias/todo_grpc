package services

import (
	"github.com/HabibElias/todo_grpc/internal/domain/entities"
	"github.com/HabibElias/todo_grpc/internal/domain/repositories"
	"github.com/google/uuid"
)

type TodoService struct {
	repo repositories.TodoRepository
}

func NewTodoService(repo repositories.TodoRepository) *TodoService {
	return &TodoService{repo: repo}
}

func (s *TodoService) GetTodos() (*[]entities.Todo, error) {
	return s.repo.FindAll()
}

func (s *TodoService) GetTodosPaginated(page, limit int32) (*[]entities.Todo, int64, error) {
	return s.repo.FindAllPaginated(page, limit)
}

func (s *TodoService) CreateTodo(todo *entities.Todo) error {
	return s.repo.Create(todo)
}

func (s *TodoService) DeleteTodo(id uuid.UUID) error {
	return s.repo.Delete(id)
}

func (s *TodoService) UpdateTodo(todo *entities.Todo) error {
	return s.repo.Update(todo)
}
