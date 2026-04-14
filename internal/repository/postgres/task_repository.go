package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	taskdomain "example.com/taskservice/internal/domain/task"
)

// Repository реализует хранилище задач на базе PostgreSQL.
type Repository struct {
	pool *pgxpool.Pool
}

// New создаёт новый экземпляр репозитория с переданным пулом соединений.
func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// Create сохраняет задачу в базе данных и возвращает её с заполненным ID.
func (r *Repository) Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		INSERT INTO tasks (title, description, status, scheduled_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, title, description, status, scheduled_at, created_at, updated_at
	`

	row := r.pool.QueryRow(
		ctx, query,
		task.Title, task.Description, task.Status,
		task.ScheduledAt, task.CreatedAt, task.UpdatedAt,
	)

	created, err := scanTask(row)
	if err != nil {
		return nil, err
	}

	return created, nil
}

// GetByID возвращает задачу по её идентификатору.
// Если задача не найдена, возвращает taskdomain.ErrNotFound.
func (r *Repository) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, scheduled_at, created_at, updated_at
		FROM tasks
		WHERE id = $1
	`

	row := r.pool.QueryRow(ctx, query, id)
	found, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}

		return nil, err
	}

	return found, nil
}

// Update обновляет задачу в базе данных и возвращает актуальные данные.
// Если задача не найдена, возвращает taskdomain.ErrNotFound.
func (r *Repository) Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		UPDATE tasks
		SET title       = $1,
		    description = $2,
		    status      = $3,
		    updated_at  = $4
		WHERE id = $5
		RETURNING id, title, description, status, scheduled_at, created_at, updated_at
	`

	row := r.pool.QueryRow(
		ctx, query,
		task.Title, task.Description, task.Status,
		task.UpdatedAt, task.ID,
	)

	updated, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}

		return nil, err
	}

	return updated, nil
}

// Delete удаляет задачу по идентификатору.
// Если задача не найдена, возвращает taskdomain.ErrNotFound.
func (r *Repository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM tasks WHERE id = $1`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return taskdomain.ErrNotFound
	}

	return nil
}

// List возвращает все задачи, отсортированные по убыванию ID.
func (r *Repository) List(ctx context.Context) ([]taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, scheduled_at, created_at, updated_at
		FROM tasks
		ORDER BY id DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]taskdomain.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, *task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

// taskScanner объединяет интерфейсы pgx.Row и pgx.Rows для универсального сканирования.
type taskScanner interface {
	Scan(dest ...any) error
}

// scanTask читает строку из результата запроса и возвращает доменную сущность задачи.
func scanTask(scanner taskScanner) (*taskdomain.Task, error) {
	var (
		task   taskdomain.Task
		status string
	)

	if err := scanner.Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&status,
		&task.ScheduledAt,
		&task.CreatedAt,
		&task.UpdatedAt,
	); err != nil {
		return nil, err
	}

	task.Status = taskdomain.Status(status)

	return &task, nil
}
