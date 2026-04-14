package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

// taskCreateDTO описывает тело запроса для создания одиночной задачи.
type taskCreateDTO struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	ScheduledAt time.Time         `json:"scheduled_at"`
}

// taskUpdateDTO описывает тело запроса для обновления задачи.
type taskUpdateDTO struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
}

// taskDTO описывает представление задачи в ответе API.
type taskDTO struct {
	ID          int64             `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	ScheduledAt time.Time         `json:"scheduled_at"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// newTaskDTO преобразует доменную модель задачи в DTO для ответа.
func newTaskDTO(task *taskdomain.Task) taskDTO {
	return taskDTO{
		ID:          task.ID,
		Title:       task.Title,
		Description: task.Description,
		Status:      task.Status,
		ScheduledAt: task.ScheduledAt,
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
	}
}

// recurrenceDTO описывает правило периодичности в запросе на создание серии задач.
type recurrenceDTO struct {
	// Type — тип периодичности: "daily", "monthly", "specific_dates", "even_odd_days".
	Type taskdomain.RecurrenceType `json:"type"`

	// DailyInterval — интервал в днях для типа "daily" (минимум 1).
	DailyInterval int `json:"daily_interval,omitempty"`

	// MonthDays — числа месяца (1–30) для типа "monthly".
	MonthDays []int `json:"month_days,omitempty"`

	// SpecificDates — конкретные даты для типа "specific_dates" (формат "2006-01-02").
	SpecificDates []string `json:"specific_dates,omitempty"`

	// Parity — чётность для типа "even_odd_days": "even" (чётные) или "odd" (нечётные).
	Parity taskdomain.Parity `json:"parity,omitempty"`

	// StartDate — начало диапазона генерации (формат "2006-01-02").
	// Используется для типов "daily", "monthly", "even_odd_days".
	StartDate string `json:"start_date,omitempty"`

	// EndDate — конец диапазона генерации (формат "2006-01-02").
	// Используется для типов "daily", "monthly", "even_odd_days".
	EndDate string `json:"end_date,omitempty"`
}

// taskRecurringCreateDTO описывает тело запроса для создания серии периодических задач.
type taskRecurringCreateDTO struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	Recurrence  recurrenceDTO     `json:"recurrence"`
}
