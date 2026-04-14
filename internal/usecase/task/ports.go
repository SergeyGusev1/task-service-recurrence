package task

import (
	"context"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

// Repository описывает интерфейс хранилища задач.
type Repository interface {
	Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]taskdomain.Task, error)
}

// Usecase описывает интерфейс бизнес-логики для работы с задачами.
type Usecase interface {
	Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error)
	CreateRecurring(ctx context.Context, input CreateRecurringInput) ([]taskdomain.Task, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]taskdomain.Task, error)
}

// CreateInput содержит данные для создания одиночной задачи.
type CreateInput struct {
	Title       string
	Description string
	Status      taskdomain.Status
	ScheduledAt time.Time
}

// UpdateInput содержит данные для обновления задачи.
type UpdateInput struct {
	Title       string
	Description string
	Status      taskdomain.Status
}

// CreateRecurringInput содержит данные для создания серии периодических задач.
type CreateRecurringInput struct {
	Title       string
	Description string
	Status      taskdomain.Status
	Recurrence  taskdomain.RecurrenceRule
}
