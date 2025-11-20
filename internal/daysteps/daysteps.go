package daysteps

import (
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

// parsePackage разбирает строку формата "steps,duration" = data
// и возвращает количество шагов в виде int целого положительного числа
// и продолжительности в виде time.Duration в формате например "2h30m"
// в случаи ощибки возвращает 0,0, error
func parsePackage(data string) (int, time.Duration, error) {
	// TODO: реализовать функцию

	sl := strings.Split(data, ",")
	if len(sl) != 2 {
		return 0, 0, fmt.Errorf("длина слайса не соответствует заданому формату функции parsePackage")

	}
	step := sl[0]
	durat := strings.TrimSpace(sl[1])

	st, err := strconv.Atoi(step)
	if err != nil {
		return 0, 0, fmt.Errorf("не удалось преобразовать количество шагов %q , %w", step, err)
	}
	if st <= 0 {
		return 0, 0, fmt.Errorf("значение шагов должно быть больше 0 ")
	}
	dur, err := time.ParseDuration(durat)
	if err != nil {
		return 0, 0, fmt.Errorf("не удалось преобразовать время %q :%w", durat, err)
	}
	if dur <= 0 {
		return 0, 0, fmt.Errorf("значение длительности должно быть больше 0")
	}
	return st, dur, nil
}

// DayActionInfo формирует вывод о активности пользователя
// принимает параметры data формата "int,time.Duration"
// а так же вес пользователя - weight и рост height типом float64
//
// основная функция парсить количество шагов и продолжительность через parsePackage
// вычислять пройденную дистанцию
// вычислять количество каллорий через WalkingSpentCalories
// формировать ны выход текстовый отчет
func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию
	steps, dur, err := parsePackage(data)
	if err != nil {
		log.Printf("ошибка при парсинге: %v", err)
		return ""
	}

	if steps <= 0 {
		log.Printf("количество шагов должно быть больше 0, получено %d", steps)
		return ""
	}

	metrStep := float64(steps) * stepLength

	kiloStep := metrStep / mInKm

	callories, err := spentcalories.WalkingSpentCalories(steps, weight, height, dur)
	if err != nil {
		log.Printf("ошибка вычисления калорий: %v", err)
		return ""
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, kiloStep, callories)

}
