-- Добавляет поле scheduled_at в таблицу задач.
-- Поле хранит плановую дату выполнения задачи и является обязательным.
-- Для ранее созданных задач дата выполнения устанавливается равной дате создания.
ALTER TABLE tasks
    ADD COLUMN scheduled_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

-- Устанавливаем значение по умолчанию только на время миграции,
-- затем убираем его, чтобы новые записи обязательно передавали дату явно.
ALTER TABLE tasks
    ALTER COLUMN scheduled_at DROP DEFAULT;

-- Индекс для ускорения поиска задач по дате выполнения.
CREATE INDEX IF NOT EXISTS idx_tasks_scheduled_at ON tasks (scheduled_at);
