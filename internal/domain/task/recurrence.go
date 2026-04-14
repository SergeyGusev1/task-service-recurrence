package task

import (
	"fmt"
	"sort"
	"time"
)

// RecurrenceType определяет тип повторяемости задачи.
type RecurrenceType string

const (
	// RecurrenceDaily — задача повторяется каждые N дней.
	RecurrenceDaily RecurrenceType = "daily"

	// RecurrenceMonthly — задача создаётся в заданные числа каждого месяца
	// в пределах указанного диапазона дат.
	RecurrenceMonthly RecurrenceType = "monthly"

	// RecurrenceSpecificDates — задача создаётся только на конкретные указанные даты.
	RecurrenceSpecificDates RecurrenceType = "specific_dates"

	// RecurrenceEvenOddDays — задача создаётся только в чётные или нечётные числа месяца.
	RecurrenceEvenOddDays RecurrenceType = "even_odd_days"
)

// Parity определяет чётность чисел месяца для типа RecurrenceEvenOddDays.
type Parity string

const (
	// ParityEven — только чётные числа месяца (2, 4, 6, ...).
	ParityEven Parity = "even"
	// ParityOdd — только нечётные числа месяца (1, 3, 5, ...).
	ParityOdd Parity = "odd"
)

// Valid проверяет, является ли тип периодичности допустимым.
func (t RecurrenceType) Valid() bool {
	switch t {
	case RecurrenceDaily, RecurrenceMonthly, RecurrenceSpecificDates, RecurrenceEvenOddDays:
		return true
	default:
		return false
	}
}

// Valid проверяет, является ли значение чётности допустимым.
func (p Parity) Valid() bool {
	return p == ParityEven || p == ParityOdd
}

// RecurrenceRule описывает правило периодического повторения задачи.
// Набор заполненных полей зависит от типа периодичности:
//   - Daily:         DailyInterval, StartDate, EndDate
//   - Monthly:       MonthDays, StartDate, EndDate
//   - SpecificDates: SpecificDates
//   - EvenOddDays:   Parity, StartDate, EndDate
type RecurrenceRule struct {
	Type RecurrenceType

	// DailyInterval задаёт интервал в днях для типа Daily (минимум 1).
	DailyInterval int

	// MonthDays содержит числа месяца (1–30) для типа Monthly.
	MonthDays []int

	// SpecificDates содержит конкретные даты для типа SpecificDates.
	SpecificDates []time.Time

	// Parity задаёт чётность дней для типа EvenOddDays.
	Parity Parity

	// StartDate — начало диапазона генерации (включительно).
	// Используется для типов Daily, Monthly, EvenOddDays.
	StartDate time.Time

	// EndDate — конец диапазона генерации (включительно).
	// Используется для типов Daily, Monthly, EvenOddDays.
	EndDate time.Time
}

// Validate проверяет корректность правила периодичности.
func (r RecurrenceRule) Validate() error {
	if !r.Type.Valid() {
		return fmt.Errorf("неизвестный тип периодичности: %q", r.Type)
	}

	switch r.Type {
	case RecurrenceDaily:
		if r.DailyInterval < 1 {
			return fmt.Errorf("интервал повторения должен быть не менее 1 дня")
		}
		if err := validateDateRange(r.StartDate, r.EndDate); err != nil {
			return err
		}

	case RecurrenceMonthly:
		if len(r.MonthDays) == 0 {
			return fmt.Errorf("необходимо указать хотя бы одно число месяца")
		}
		for _, d := range r.MonthDays {
			if d < 1 || d > 30 {
				return fmt.Errorf("число месяца должно быть в диапазоне от 1 до 30, получено: %d", d)
			}
		}
		if err := validateDateRange(r.StartDate, r.EndDate); err != nil {
			return err
		}

	case RecurrenceSpecificDates:
		if len(r.SpecificDates) == 0 {
			return fmt.Errorf("необходимо указать хотя бы одну дату")
		}

	case RecurrenceEvenOddDays:
		if !r.Parity.Valid() {
			return fmt.Errorf("недопустимое значение чётности: %q (ожидается %q или %q)", r.Parity, ParityEven, ParityOdd)
		}
		if err := validateDateRange(r.StartDate, r.EndDate); err != nil {
			return err
		}
	}

	return nil
}

// GenerateDates возвращает отсортированный список дат, на которые нужно создать задачи
// в соответствии с правилом периодичности.
func (r RecurrenceRule) GenerateDates() []time.Time {
	switch r.Type {
	case RecurrenceDaily:
		return generateDailyDates(r.StartDate, r.EndDate, r.DailyInterval)
	case RecurrenceMonthly:
		return generateMonthlyDates(r.StartDate, r.EndDate, r.MonthDays)
	case RecurrenceSpecificDates:
		return sortedDates(r.SpecificDates)
	case RecurrenceEvenOddDays:
		return generateEvenOddDates(r.StartDate, r.EndDate, r.Parity)
	default:
		return nil
	}
}

// generateDailyDates генерирует даты с заданным интервалом в днях.
func generateDailyDates(start, end time.Time, interval int) []time.Time {
	var dates []time.Time
	for d := truncateToDay(start); !d.After(truncateToDay(end)); d = d.AddDate(0, 0, interval) {
		dates = append(dates, d)
	}
	return dates
}

// generateMonthlyDates генерирует даты для заданных чисел месяца внутри диапазона.
func generateMonthlyDates(start, end time.Time, days []int) []time.Time {
	startDay := truncateToDay(start)
	endDay := truncateToDay(end)

	// Перебираем все месяцы в диапазоне.
	var dates []time.Time
	current := time.Date(startDay.Year(), startDay.Month(), 1, 0, 0, 0, 0, time.UTC)
	endMonth := time.Date(endDay.Year(), endDay.Month(), 1, 0, 0, 0, 0, time.UTC)

	for !current.After(endMonth) {
		for _, day := range days {
			// Проверяем, что такое число существует в данном месяце.
			candidate := time.Date(current.Year(), current.Month(), day, 0, 0, 0, 0, time.UTC)
			if candidate.Month() != current.Month() {
				// Переполнение (например, 30 февраля) — пропускаем.
				continue
			}
			if !candidate.Before(startDay) && !candidate.After(endDay) {
				dates = append(dates, candidate)
			}
		}
		current = current.AddDate(0, 1, 0)
	}

	sort.Slice(dates, func(i, j int) bool {
		return dates[i].Before(dates[j])
	})
	return dates
}

// generateEvenOddDates генерирует даты с чётными или нечётными числами месяца.
func generateEvenOddDates(start, end time.Time, parity Parity) []time.Time {
	var dates []time.Time
	for d := truncateToDay(start); !d.After(truncateToDay(end)); d = d.AddDate(0, 0, 1) {
		dayNum := d.Day()
		if parity == ParityEven && dayNum%2 == 0 {
			dates = append(dates, d)
		} else if parity == ParityOdd && dayNum%2 != 0 {
			dates = append(dates, d)
		}
	}
	return dates
}

// sortedDates возвращает копию слайса дат, отсортированного по возрастанию.
func sortedDates(dates []time.Time) []time.Time {
	result := make([]time.Time, len(dates))
	copy(result, dates)
	sort.Slice(result, func(i, j int) bool {
		return result[i].Before(result[j])
	})
	return result
}

// truncateToDay обрезает время до начала суток (полночь UTC).
func truncateToDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// validateDateRange проверяет корректность диапазона дат.
func validateDateRange(start, end time.Time) error {
	if start.IsZero() {
		return fmt.Errorf("начальная дата диапазона обязательна")
	}
	if end.IsZero() {
		return fmt.Errorf("конечная дата диапазона обязательна")
	}
	if end.Before(start) {
		return fmt.Errorf("конечная дата не может быть раньше начальной")
	}
	return nil
}
