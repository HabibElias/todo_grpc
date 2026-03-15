package repositories

import (
	"github.com/HabibElias/todo_grpc/internal/domain/entities"
	"github.com/google/uuid"
)

type TodoRepository interface {
	FindAll() (*[]entities.Todo, error)
	FindAllPaginated(page, limit int32) (*[]entities.Todo, int64, error)
	FindByID(id uuid.UUID) (*entities.Todo, error)
	Create(todo *entities.Todo) error
	Update(todo *entities.Todo) error
	Delete(id uuid.UUID) error
}
