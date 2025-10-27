package spentcalories

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

var (
	errHeight   = errors.New("the height must be greater than 0")
	errWeight   = errors.New("the weight must be greater than 0")
	errDuration = errors.New("the duration must be greater than 0")
	errSteps    = errors.New("the number of steps must be greater than 0")
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

// parseTraining принимает строку с данными формата "3456,Ходьба,3h00m"
// Возвращаем количество шагов, вид активности, время занятия, ошибку.
func parseTraining(data string) (int, string, time.Duration, error) {

	parts := strings.Split(data, ",")
	// parts длинна должена быть равна 3.
	if len(parts) != 3 {
		return 0, "", 0, errors.New("the length must be equal to 3")
	}

	steps, err := strconv.Atoi(parts[0]) // Шаги
	if err != nil {
		return 0, "", 0, err
	}
	// parts[0] количество шагов должно быть больше 0
	if steps <= 0 {
		return 0, "", 0, errSteps
	}

	duration, err := time.ParseDuration(parts[2]) // Время
	if err != nil {
		return 0, "", 0, err
	}
	// parts[2] время должно быть больше 0
	if duration <= 0 {
		return 0, "", 0, errDuration
	}

	activity := parts[1]

	return steps, activity, duration, nil

}

func distance(steps int, height float64) float64 {

	stepLength := height * stepLengthCoefficient

	distanceWalking := (stepLength * float64(steps)) / mInKm

	return distanceWalking
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {

	// duration продолжительность больше 0
	if duration <= 0 {
		log.Println(errDuration)
		return 0
	}

	distanceWalking := distance(steps, height)

	awerageSpeed := distanceWalking / duration.Hours()

	return awerageSpeed

}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	// steps количество шагов должно быть больше 0
	if steps <= 0 {
		return 0, errSteps
	}

	// duration продолжительность больше 0
	if duration <= 0 {
		return 0, errDuration
	}

	// weight продолжительность больше 0
	if weight <= 0 {
		return 0, errWeight
	}

	// height продолжительность больше 0
	if height <= 0 {
		return 0, errHeight
	}

	awerageSpeed := meanSpeed(steps, height, duration)

	calories := (weight * awerageSpeed * duration.Minutes()) / minInH

	return calories, nil

}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	// steps количество шагов должно быть больше 0
	if steps <= 0 {
		return 0, errSteps
	}

	// duration продолжительность больше 0
	if duration <= 0 {
		return 0, errDuration
	}

	// weight продолжительность больше 0
	if weight <= 0 {
		return 0, errWeight
	}

	// height продолжительность больше 0
	if height <= 0 {
		return 0, errHeight
	}

	awerageSpeed := meanSpeed(steps, height, duration)

	calories := (weight * awerageSpeed * duration.Minutes()) / minInH

	return calories * walkingCaloriesCoefficient, nil
}

func TrainingInfo(data string, weight, height float64) (string, error) {

	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}
	var calories float64
	switch activity {
	case "Бег":
		calories, err = RunningSpentCalories(steps, weight, height, duration)
	case "Ходьба":
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
	if err != nil {
		return "", err
	}

	distns := distance(steps, height)
	speed := meanSpeed(steps, height, duration)

	info := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", activity, duration.Hours(), distns, speed, calories)

	return info, nil
}
