package task

import (
	"context"
	"fmt"
	"strings"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

// Service реализует бизнес-логику работы с задачами.
type Service struct {
	repo Repository
	now  func() time.Time
}

// NewService создаёт новый экземпляр Service с заданным репозиторием.
func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
		now:  func() time.Time { return time.Now().UTC() },
	}
}

// Create создаёт одиночную задачу с указанной датой выполнения.
func (s *Service) Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error) {
	normalized, err := validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	now := s.now()
	model := &taskdomain.Task{
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		ScheduledAt: normalized.ScheduledAt,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	created, err := s.repo.Create(ctx, model)
	if err != nil {
		return nil, err
	}

	return created, nil
}

// CreateRecurring создаёт серию задач по правилу периодичности.
// Возвращает список созданных задач.
func (s *Service) CreateRecurring(ctx context.Context, input CreateRecurringInput) ([]taskdomain.Task, error) {
	normalized, err := validateCreateRecurringInput(input)
	if err != nil {
		return nil, err
	}

	dates := normalized.Recurrence.GenerateDates()
	if len(dates) == 0 {
		return nil, fmt.Errorf("%w: заданные параметры периодичности не порождают ни одной даты", ErrInvalidInput)
	}

	now := s.now()
	tasks := make([]taskdomain.Task, 0, len(dates))

	for _, scheduledAt := range dates {
		model := &taskdomain.Task{
			Title:       normalized.Title,
			Description: normalized.Description,
			Status:      normalized.Status,
			ScheduledAt: scheduledAt,
			CreatedAt:   now,
			UpdatedAt:   now,
		}

		created, err := s.repo.Create(ctx, model)
		if err != nil {
			return nil, fmt.Errorf("ошибка при создании задачи на %s: %w", scheduledAt.Format("2006-01-02"), err)
		}

		tasks = append(tasks, *created)
	}

	return tasks, nil
}

// GetByID возвращает задачу по её идентификатору.
func (s *Service) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.GetByID(ctx, id)
}

// Update обновляет данные задачи по её идентификатору.
func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	normalized, err := validateUpdateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		ID:          id,
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		UpdatedAt:   s.now(),
	}

	updated, err := s.repo.Update(ctx, model)
	if err != nil {
		return nil, err
	}

	return updated, nil
}

// Delete удаляет задачу по её идентификатору.
func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.Delete(ctx, id)
}

// List возвращает список всех задач, отсортированных по убыванию ID.
func (s *Service) List(ctx context.Context) ([]taskdomain.Task, error) {
	return s.repo.List(ctx)
}

// validateCreateInput нормализует и проверяет входные данные для создания задачи.
func validateCreateInput(input CreateInput) (CreateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return CreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if input.Status == "" {
		input.Status = taskdomain.StatusNew
	}

	if !input.Status.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	if input.ScheduledAt.IsZero() {
		return CreateInput{}, fmt.Errorf("%w: scheduled_at is required", ErrInvalidInput)
	}

	return input, nil
}

// validateCreateRecurringInput нормализует и проверяет входные данные
// для создания периодических задач.
func validateCreateRecurringInput(input CreateRecurringInput) (CreateRecurringInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return CreateRecurringInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if input.Status == "" {
		input.Status = taskdomain.StatusNew
	}

	if !input.Status.Valid() {
		return CreateRecurringInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	if err := input.Recurrence.Validate(); err != nil {
		return CreateRecurringInput{}, fmt.Errorf("%w: %s", ErrInvalidInput, err.Error())
	}

	return input, nil
}

// validateUpdateInput нормализует и проверяет входные данные для обновления задачи.
func validateUpdateInput(input UpdateInput) (UpdateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return UpdateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if !input.Status.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	return input, nil
}
