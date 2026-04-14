package handlers

import (
	"fmt"
	"net/http"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
	taskusecase "example.com/taskservice/internal/usecase/task"
)

// dateLayout — формат даты, принимаемый в запросах на создание периодических задач.
const dateLayout = "2006-01-02"

// RecurringTaskHandler обрабатывает HTTP-запросы для создания периодических задач.
type RecurringTaskHandler struct {
	usecase taskusecase.Usecase
}

// NewRecurringTaskHandler создаёт новый обработчик периодических задач.
func NewRecurringTaskHandler(usecase taskusecase.Usecase) *RecurringTaskHandler {
	return &RecurringTaskHandler{usecase: usecase}
}

// CreateRecurring обрабатывает запрос на создание серии периодических задач.
// POST /api/v1/tasks/recurring
//
// Принимает правило периодичности и создаёт по одной задаче на каждую
// дату, которую порождает это правило. Возвращает список созданных задач.
func (h *RecurringTaskHandler) CreateRecurring(w http.ResponseWriter, r *http.Request) {
	var req taskRecurringCreateDTO
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	rule, err := parseRecurrenceRule(req.Recurrence)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	created, err := h.usecase.CreateRecurring(r.Context(), taskusecase.CreateRecurringInput{
		Title:       req.Title,
		Description: req.Description,
		Status:      req.Status,
		Recurrence:  rule,
	})
	if err != nil {
		writeUsecaseError(w, err)
		return
	}

	response := make([]taskDTO, 0, len(created))
	for i := range created {
		response = append(response, newTaskDTO(&created[i]))
	}

	writeJSON(w, http.StatusCreated, response)
}

// parseRecurrenceRule преобразует DTO правила периодичности в доменную модель.
func parseRecurrenceRule(dto recurrenceDTO) (taskdomain.RecurrenceRule, error) {
	rule := taskdomain.RecurrenceRule{
		Type:          dto.Type,
		DailyInterval: dto.DailyInterval,
		MonthDays:     dto.MonthDays,
		Parity:        dto.Parity,
	}

	// Парсим даты диапазона для типов, которые их используют.
	if dto.StartDate != "" {
		t, err := time.Parse(dateLayout, dto.StartDate)
		if err != nil {
			return taskdomain.RecurrenceRule{}, fmt.Errorf("некорректный формат start_date, ожидается %s: %w", dateLayout, err)
		}
		rule.StartDate = t.UTC()
	}

	if dto.EndDate != "" {
		t, err := time.Parse(dateLayout, dto.EndDate)
		if err != nil {
			return taskdomain.RecurrenceRule{}, fmt.Errorf("некорректный формат end_date, ожидается %s: %w", dateLayout, err)
		}
		rule.EndDate = t.UTC()
	}

	// Парсим конкретные даты для типа specific_dates.
	if len(dto.SpecificDates) > 0 {
		rule.SpecificDates = make([]time.Time, 0, len(dto.SpecificDates))
		for _, raw := range dto.SpecificDates {
			t, err := time.Parse(dateLayout, raw)
			if err != nil {
				return taskdomain.RecurrenceRule{}, fmt.Errorf("некорректный формат даты %q в specific_dates, ожидается %s", raw, dateLayout)
			}
			rule.SpecificDates = append(rule.SpecificDates, t.UTC())
		}
	}

	return rule, nil
}
