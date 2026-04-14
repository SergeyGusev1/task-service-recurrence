package task

import "time"

// Status представляет статус задачи.
type Status string

const (
	// StatusNew — задача создана, но ещё не взята в работу.
	StatusNew Status = "new"
	// StatusInProgress — задача находится в работе.
	StatusInProgress Status = "in_progress"
	// StatusDone — задача выполнена.
	StatusDone Status = "done"
)

// Task — основная доменная сущность трекера задач.
type Task struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      Status    `json:"status"`
	ScheduledAt time.Time `json:"scheduled_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Valid проверяет, является ли статус допустимым.
func (s Status) Valid() bool {
	switch s {
	case StatusNew, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}
