package api

import (
	"errors"
	"sort"
	"strconv"
	"strings"
	"time"
)

func afterNow(date, now time.Time) bool {

	return date.After(now)

}

// Парсинг для параметра даты
func daysParse(in string) ([]int, error) {

	var err error

	out := strings.Split(in, ",")

	i := 0
	daysR := make([]int, len(out))

	for _, ch := range out {

		daysR[i], err = strconv.Atoi(ch)

		if err != nil {
			return nil, err
		}

		i++
	}

	// сортировка дат в порядке возрастания
	if len(daysR) != 1 {

		if daysR[0] < 0 && daysR[1] > 0 {
			sort.Sort(sort.Reverse(sort.IntSlice(daysR)))
		} else {

			sort.Ints(daysR)
		}
	}
	return daysR, nil

}

// Расчет даты в соответствии с параметрами
func NextDate(now time.Time, dstart string, repeat string) (string, error) {

	var (
		days   []int
		months []int
		err    error
		date   time.Time
	)

	date, err = time.Parse("20060102", dstart)
	if err != nil {
		return "", err
	}

	rule := strings.Split(repeat, " ")

	// разделение параметров и обработка возможных ошибок
	if len(rule) == 0 {
		return "", errors.New("В параметре repeat — пустая строка")
	}

	if len(rule) == 1 && rule[0] != "y" {
		return "", errors.New("Указан неверный формат параметра repeat")
	}

	if len(rule) >= 2 {

		days, err = daysParse(rule[1])

		if err != nil {
			return "", err
		}

		for _, ch := range days {

			if ch < -2 || ch > 31 {
				return "", errors.New("Недопустимый день месяца")
			}
		}
	}

	if len(rule) == 3 {
		months, err = daysParse(rule[2])
		if err != nil {
			return "", err
		}

		for _, ch := range months {

			if ch < 1 || ch > 12 {
				return "", errors.New("Недопустимый месяц")
			}
		}
	}

	// ===========================================================================

	switch rule[0] {

	// задача переносится на указанное число дней
	case "d":

		if (days[0] <= 0) || (days[0] > 400) {
			return "", errors.New("Задан неверный формат. Число дней меньше 1 или превышено максимальное допустимое значение")
		}

		for {
			date = date.AddDate(0, 0, days[0])
			if afterNow(date, now) {
				break
			}
		}
		//		}

		// задача выполняется ежегодно
	case "y":

		for {
			date = date.AddDate(1, 0, 0)

			if afterNow(date, now) {
				break
			}

		}

		// задача назначается в указанные дни недели
	case "w":

	top:
		for {
			weekDay := int(date.Weekday())

			for _, ch := range days {

				if ch < 0 || ch > 7 {
					return "", errors.New("Недопустимое значение дня недели")
				}

				if ch >= weekDay {
					date = date.AddDate(0, 0, (ch - weekDay))
					if afterNow(date, now) {
						break top
					}
				}
			}
			date = date.AddDate(0, 0, (8 - weekDay))
		}

		// задача назначается в указанные дни месяца
	case "m":

		// ============ для месяца и дня ===============

		var nextDate time.Time
		nextDate = time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)

		if len(months) > 0 {

			for {
				for _, m := range months {

					for _, d := range days {

						if d < 0 {

							nextDate = time.Date(nextDate.Year(), time.Month(m+1), 1, 0, 0, 0, 0, time.UTC)
							nextDate = nextDate.AddDate(0, 0, d)

						} else {

							nextDate = time.Date(nextDate.Year(), time.Month(m), d, 0, 0, 0, 0, time.UTC)
						}

						if afterNow(nextDate, now) {

							return nextDate.Format("20060102"), nil
						}

					}

				}
				nextDate = time.Date(nextDate.Year()+1, time.Month(1), 1, 0, 0, 0, 0, time.UTC)
			}
		}

		for {

			for _, d := range days {

				if d < 0 {

					nextDate = time.Date(nextDate.Year(), nextDate.Month()+1, 1, 0, 0, 0, 0, time.UTC)
					nextDate = nextDate.AddDate(0, 0, d)

				} else {

					cyrrentDate := time.Date(nextDate.Year(), nextDate.Month(), nextDate.Day(), 0, 0, 0, 0, time.UTC)
					nextDate = time.Date(nextDate.Year(), nextDate.Month(), d, 0, 0, 0, 0, time.UTC)

					if cyrrentDate.Year() != nextDate.Year() || cyrrentDate.Month() != nextDate.Month() {
						nextDate = time.Date(nextDate.Year(), nextDate.Month(), d, 0, 0, 0, 0, time.UTC)
					}
				}

				if afterNow(nextDate, now) {

					return nextDate.Format("20060102"), nil
				}

			}

			nextDate = time.Date(nextDate.Year(), nextDate.Month()+1, 1, 0, 0, 0, 0, time.UTC)

		}

	// указан неверный формат repeat
	default:
		return "", errors.New("Указан неверный формат repeat")
	}

	return date.Format("20060102"), nil

}
