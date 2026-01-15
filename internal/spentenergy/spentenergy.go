package spentenergy

import (
	"fmt"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("некорректные параметры")
	}

	mediumSpeed := MeanSpeed(steps, height, duration)
	durationMinutes := duration.Minutes()

	calories := (weight * mediumSpeed * durationMinutes) / float64(minInH)
	finalCalories := calories * walkingCaloriesCoefficient

	return finalCalories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("некорректные параметры")
	}

	mediumSpeed := MeanSpeed(steps, height, duration)

	durationMinutes := duration.Minutes()
	calories := (weight * mediumSpeed * durationMinutes) / float64(minInH)

	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}

	distanc := Distance(steps, height)

	averageSpeed := distanc / duration.Hours()
	return averageSpeed
}

func Distance(steps int, height float64) float64 {
	stepLength := stepLengthCoefficient * height
	distanceMeters := float64(steps) * stepLength
	distanceKilometers := distanceMeters / float64(mInKm)
	return distanceKilometers
}
