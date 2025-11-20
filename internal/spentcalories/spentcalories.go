package spentcalories

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

// parseTraining парсит строку формата "шаги(int),активность(string),продолжительность(time.Duration)"
// и возвращает количество шагов
// вид активности
// продолжительность
// nil если нет ошибки
// если есть ошибка то функция вернет 0,"",0, и ошибку
func parseTraining(data string) (int, string, time.Duration, error) {
	// TODO: реализовать функцию
	data = strings.TrimSpace(data)
	sl := strings.Split(data, ",")
	if len(sl) != 3 {
		return 0, "", 0, fmt.Errorf("длина слайса не соответствует заданному формату функции parseTraning")
	}

	step := strings.TrimSpace(sl[0])
	act := strings.TrimSpace(sl[1])
	durat := strings.TrimSpace(sl[2])

	st, err := strconv.Atoi(step)
	if err != nil {
		return 0, "", 0, fmt.Errorf("не удалось преобразовать количество шагов %q , %w", step, err)
	}
	if st <= 0 {
		return 0, "", 0, fmt.Errorf("значение шагов должно быть больше 0  ")
	}

	dur, err := time.ParseDuration(durat)
	if err != nil {
		return 0, "", 0, fmt.Errorf("не удалось преобразовать время %q :%w", durat, err)
	}
	if dur <= 0 {
		return 0, "", 0, fmt.Errorf("значение длительности должно быть больше 0")
	}
	return st, act, dur, nil

}

// distance вычисляет дистанцию в километрах
// принимает количество шагов - steps и рост пользователя - height

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	stepLength := height * stepLengthCoefficient

	distMeter := stepLength * float64(steps)

	distKilo := distMeter / mInKm

	return distKilo
}

// meanSpeed вычисляет среднюю скорость рользователя
// принимает  количество шагов - steps , рост пользователя - height и продолжительность - duration
// если продолжительность меньше или равна 0 возвращает 0
// вычисляет пройденную дистанцию через distance(steps int, height float64)

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 {
		return 0
	}
	dist := distance(steps, height)
	hour := duration.Hours()
	return dist / hour
}

// TrainingInfo формирует отчет о трениковке
// data строка формата "шаги,активность,длительность"
// weight, height - вес и рост пользователя
// Разбиваем строку parseTraining(data) на шаги активность и длительность
// в случаи ошибки логируем ее в log.Println(err) и возвращаем ошибку
// проверяем тип активности и в зависимости от типа бег или ходьба
// вычисляем среднюю скорость( meanSpeed(steps, height, duration)) , дистанцию (distance(steps, height))
// и калории (RunningSpentCalories(steps, weight, height, duration) или WalkingSpentCalories(steps, weight, height, duration))
// формируем отчет на основе полученных значений и возвращаем его
func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию
	steps, act, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", fmt.Errorf("ошибка парсинга: %w", err)
	}
	dist := 0.00
	avSpeed := 0.00
	calories := 0.00

	switch act {
	case "Бег":
		dist = distance(steps, height)
		avSpeed = meanSpeed(steps, height, duration)
		calories, err = RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", fmt.Errorf("ошибка при вычислении калорий: %w", err)
		}

	case "Ходьба":
		dist = distance(steps, height)
		avSpeed = meanSpeed(steps, height, duration)
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", fmt.Errorf("ошибка при вычислении калорий: %w", err)
		}

	default:
		return "", fmt.Errorf("неизвестный тип тренировки: %s", act)
	}

	hour := duration.Hours()

	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", act, hour, dist, avSpeed, calories)

	return result, nil
}

// RunningSpentCalories вычисляет количество каллорий потраченных пользователем
// принимает количество шагов - steps
// вес и рост пользователя - weight , height
// продолжительность - duration
// проверяем все ли параметры больше 0 если нет возвращаем 0 и ошибку
// у нас есть проверка на не нулевое значение duration в meanSpeed но там мы не возвращаем ошибку а только 0
// вычисляем среднюю скорость через meanSpeed(steps int, height float64, duration time.Duration)
// переводим продолжительность в минуты (duration.Minutes())
// возвращаем количество калорий (float64)
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("некорректные входные параметры ")
	}
	avSpeed := meanSpeed(steps, height, duration)
	durMinut := duration.Minutes()
	calories := (weight * avSpeed * durMinut) / minInH
	return calories, nil
}

// WalkingSpentCalories вычисляет количество каллорий потраченных пользователем
// принимает количество шагов - steps
// вес и рост пользователя - weight , height
// продолжительность - duration
// проверяем все ли параметры больше 0 если нет возвращаем 0 и ошибку
// у нас есть проверка на не нулевое значение duration в meanSpeed но там мы не возвращаем ошибку а только 0
// вычисляем среднюю скорость через meanSpeed(steps int, height float64, duration time.Duration)
// переводим продолжительность в минуты (duration.Minutes())
// возвращаем количество калорий (float64) умноженное на соответствующий коэффициент walkingCaloriesCoefficient
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("некорректные входные параметры ")
	}
	avSpeed := meanSpeed(steps, height, duration)
	durMinut := duration.Minutes()
	calories := (weight * avSpeed * durMinut) / minInH
	return calories * walkingCaloriesCoefficient, nil
}
