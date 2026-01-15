package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	// TODO: добавить поля
	Steps                 int           // Количество шагов
	TrainingType          string        // Тип тренировки (бег или ходьба)
	Duration              time.Duration // Длительность тренировки
	personaldata.Personal               // Встроенная структура Personal
}

func (t *Training) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")
	if len(parts) != 3 {
		return fmt.Errorf("ожидалось 3 элемента, получено %d", len(parts))
	}

	// 1. Парсим шаги и сразу проверяем на <= 0
	steps, err := strconv.Atoi(parts[0]) // Без TrimSpace!
	if err != nil {
		return err
	}
	if steps <= 0 {
		return fmt.Errorf("количество шагов должно быть больше нуля, получено: %d", steps)
	}
	t.Steps = steps

	// 2. Тип тренировки
	t.TrainingType = parts[1]

	// 3. Парсим длительность и сразу проверяем на <= 0
	duration, err := time.ParseDuration(parts[2]) // Без TrimSpace!
	if err != nil {
		return err
	}
	if duration <= 0 {
		return fmt.Errorf("длительность тренировки должна быть больше нуля, получено: %v", duration)
	}
	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {

	distance := spentenergy.Distance(t.Steps, t.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	var calories float64
	var err error

	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", fmt.Errorf("неизвестный тип тренировки: %s", t.TrainingType)
	}
	if err != nil {
		return "", err
	}

	report := fmt.Sprintf(
		"Тип тренировки: %s\n"+
			"Длительность: %.2f ч.\n"+
			"Дистанция: %.2f км.\n"+
			"Скорость: %.2f км/ч\n"+
			"Сожгли калорий: %.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		distance,
		meanSpeed,
		calories,
	)

	return report, nil
}
