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
	// Проверка данных на корректность
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("некорректные данные")
	}

	//рассчет средней скорости через meanSpeed()
	meanSpeed := MeanSpeed(steps, height, duration)

	// Расчет калорий
	durationInMinutes := duration.Minutes()
	calories := (weight * meanSpeed * durationInMinutes) / minInH

	return calories * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// Проверка данных на корректность
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("некорректные данные")
	}

	//рассчет средней скорости через meanSpeed()
	meanSpeed := MeanSpeed(steps, height, duration)

	// Расчет калорий
	durationInMinutes := duration.Minutes()
	calories := (weight * meanSpeed * durationInMinutes) / minInH

	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// Проверка на отрицательные числа шагов
	if steps < 0 {
		return 0
	}

	// Проверка продолжительности > 0
	if duration <= 0 {
		return 0
	}

	// Расчет дистанции
	distance := Distance(steps, height)

	// Расчет средней скорости
	meanSpeed := distance / duration.Hours()

	return meanSpeed
}

func Distance(steps int, height float64) float64 {
	// Рассчет длины шага через высоту и коэффициента
	stepLength := height * stepLengthCoefficient

	// Расчет дистанции в километрах
	distanceKm := (float64(steps) * stepLength) / mInKm

	return distanceKm
}
