package daysteps

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

// parsePackage принимает строку с данными "678,0h50m", которая содержит количество шагов и продолжительность прогулки
// Возвращаем количество шагов, время занятия, ошибку.
func parsePackage(data string) (int, time.Duration, error) {

	parts := strings.Split(data, ",")
	// parts длинна должена быть равна 2.
	if len(parts) != 2 {
		return 0, 0, errors.New("the length must be equal to 2")
	}

	steps, err := strconv.Atoi(parts[0]) // Шаги
	if err != nil {
		return 0, 0, err
	}
	// parts[0] количество шагов должно быть больше 0
	if steps <= 0 {
		return 0, 0, errors.New("the number of steps must be greater than 0")
	}

	time, err := time.ParseDuration(parts[1]) // Время
	if err != nil {
		return 0, 0, err
	}
	// parts[1] время должно быть больше 0
	if time <= 0 {
		return 0, 0, errors.New("time must be greater than 0")
	}

	return steps, time, nil

}

// DayActionInfo принимает строка с данными data, вес пользователя weight, рост пользователя height
// возвращаемое значение — строка
func DayActionInfo(data string, weight, height float64) string {

	steps, time, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}
	// steps количество шагов должно быть больше 0
	if steps <= 0 {
		err := errors.New("the number of steps must be greater than 0")
		log.Println(err)
		return ""
	}

	distanceWalking := float64(steps) * stepLength

	distanceWalking /= mInKm

	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, time)
	if err != nil {
		log.Println(err)
		return ""
	}

	info := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distanceWalking, calories)

	return info
}
