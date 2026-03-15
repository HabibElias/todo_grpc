package repositories

import (
	"github.com/HabibElias/todo_grpc/internal/domain/entities"
	"github.com/HabibElias/todo_grpc/internal/domain/repositories"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TodoRepositoryImpl struct {
	db *gorm.DB
}

func NewTodoRepository(db *gorm.DB) repositories.TodoRepository {
	return &TodoRepositoryImpl{db: db}
}

func (r *TodoRepositoryImpl) Create(todo *entities.Todo) error {
	return r.db.Create(todo).Error
}

func (r *TodoRepositoryImpl) FindAll() (*[]entities.Todo, error) {
	var todos []entities.Todo
	err := r.db.Find(&todos).Error
	return &todos, err
}

func (r *TodoRepositoryImpl) FindAllPaginated(page, limit int32) (*[]entities.Todo, int64, error) {
	var todos []entities.Todo
	var total int64

	r.db.Model(&entities.Todo{}).Count(&total)

	offset := (page - 1) * limit
	err := r.db.Offset(int(offset)).Limit(int(limit)).Find(&todos).Error
	return &todos, total, err
}

func (r *TodoRepositoryImpl) FindByID(id uuid.UUID) (*entities.Todo, error) {
	var todo entities.Todo
	err := r.db.First(&todo, id).Error
	return &todo, err
}

func (r *TodoRepositoryImpl) Update(todo *entities.Todo) error {
	return r.db.Save(todo).Error
}

func (r *TodoRepositoryImpl) Delete(id uuid.UUID) error {
	return r.db.Delete(&entities.Todo{}, id).Error
}
