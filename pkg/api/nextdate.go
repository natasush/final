package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// обработчик для /api/nextdate
func nextDayHandler(w http.ResponseWriter, r *http.Request) {
	nowStr := r.FormValue("now")
	date := r.FormValue("date")
	repeat := r.FormValue("repeat")

	now, err := time.Parse(DateFormat, nowStr)
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()}, http.StatusBadRequest)
		return
	}

	next, err := NextDate(now, date, repeat)
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()}, http.StatusBadRequest)
		return
	}

	// Возвращаем простой текст, как ожидается в тестах
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(next))
}

// NextDate для расчета даты согласно правилам повторения задачи
func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	startDate, err := time.Parse("20060102", dstart)
	if err != nil {
		return "", err
	}

	if strings.TrimSpace(repeat) == "" {
		return "", fmt.Errorf("repeat is not specified")
	}

	rules := strings.Fields(repeat)
	nextDate := startDate

	i := 0
	for i < len(rules) {
		rule := rules[i]
		switch rule {
		case "d":
			if i+1 >= len(rules) {
				return "", fmt.Errorf("incorrect value for days: d")
			}
			n, err := strconv.Atoi(rules[i+1])
			if err != nil || n < 1 || n > 400 {
				return "", fmt.Errorf("incorrect value for days: %v", rules[i+1])
			}
			// Вычисляем следующую дату после now
			if startDate.After(now) {
				// Если startDate в будущем, добавляем n дней к startDate
				nextDate = startDate.AddDate(0, 0, n)
			} else {
				// Иначе находим ближайшую дату после now
				// Используем более точный метод через даты вместо часов
				current := startDate
				for !current.After(now) {
					current = current.AddDate(0, 0, n)
				}
				nextDate = current
			}
			i += 2
			continue
		case "y":
			// Следующее ежегодное повторение относительно now, опираясь на месяц-день из startDate
			var candidate time.Time
			if startDate.After(now) {
				// Если startDate в будущем, возвращаем следующий год после startDate
				candidate = addOneYearWithLeap(startDate)
			} else {
				// Иначе ищем следующий год с тем же месяцем-днем
				candidate = time.Date(now.Year(), startDate.Month(), startDate.Day(), 0, 0, 0, 0, now.Location())
				// обработка 29 февраля в невисокосный год
				if startDate.Month() == time.February && startDate.Day() == 29 && !isLeap(candidate.Year()) {
					candidate = time.Date(candidate.Year(), time.March, 1, 0, 0, 0, 0, candidate.Location())
				}
				if !candidate.After(now) {
					candidate = addOneYearWithLeap(candidate)
				}
			}
			nextDate = candidate
			i++
			continue
		case "w":
			if i+1 >= len(rules) {
				return "", fmt.Errorf("incorrect repetition rule: w")
			}
			daysStr := rules[i+1]
			parts := strings.Split(daysStr, ",")

			// Определяем базовую дату для поиска
			baseDate := now
			if startDate.After(now) {
				// Если startDate в будущем, используем его как базу
				baseDate = startDate
			}

			// Возьмем ближайший следующий указанный день недели от baseDate
			best := -1
			bestDays := 0
			for _, p := range parts {
				dayNum, err := strconv.Atoi(strings.TrimSpace(p))
				if err != nil || dayNum < 1 || dayNum > 7 {
					return "", fmt.Errorf("incorrect value for days of the week: %v", p)
				}
				// Приведем к шкале Mon=0..Sun=6
				target := (int(baseDate.Weekday()) + 6) % 7
				cur := (dayNum - 1) % 7
				delta := (cur - target + 7) % 7
				if delta == 0 && baseDate.Equal(now) {
					// Если сегодня и это нужный день, берем следующий
					delta = 7
				} else if delta == 0 {
					// Если baseDate уже в нужный день и он в будущем, возвращаем его
					best = 0
					bestDays = 0
					break
				}
				if best == -1 || delta < best {
					best = delta
					bestDays = delta
				}
			}
			if best == -1 {
				return "", fmt.Errorf("no valid day found")
			}
			nextDate = baseDate.AddDate(0, 0, bestDays)
			i += 2
			continue
		case "m":
			next, err := handleMonthRule(now, startDate, rules, i)
			if err != nil {
				return "", err
			}
			// Для правила "m" возвращаем результат сразу, так как оно обрабатывает все токены
			return next, nil
		default:
			return "", fmt.Errorf("incorrect repetition rule: %v", rule)
		}
	}

	return nextDate.Format("20060102"), nil
}

// handleMonthRule обрабатывает правило повторения "m" (месяц)
func handleMonthRule(now, startDate time.Time, rules []string, i int) (string, error) {
	if i+1 >= len(rules) {
		return "", fmt.Errorf("incorrect repetition rule: m")
	}
	daysRule := rules[i+1]
	var monthsRule string
	if i+2 < len(rules) {
		// необязательный список месяцев
		monthsRule = rules[i+2]
		if !isMonthToken(monthsRule) {
			monthsRule = ""
		}
	}

	// Валидация дней
	rawDays := strings.Split(daysRule, ",")
	days := []int{}
	for _, s := range rawDays {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		v, err := strconv.Atoi(s)
		if err != nil || !isValidMonthDayToken(v) {
			return "", fmt.Errorf("invalid value for the day of the month: %v", s)
		}
		days = append(days, v)
	}

	// Валидация месяцев
	months := []int{}
	if monthsRule != "" {
		for _, s := range strings.Split(monthsRule, ",") {
			s = strings.TrimSpace(s)
			if s == "" {
				continue
			}
			v, err := strconv.Atoi(s)
			if err != nil || v < 1 || v > 12 {
				return "", fmt.Errorf("invalid month: %v", s)
			}
			months = append(months, v)
		}
	}

	limitBase := now
	if monthsRule == "" {
		if startDate.After(limitBase) {
			limitBase = startDate
		}
	}

	loc := startDate.Location()
	bestTime := time.Time{}
	for step := 0; step < 36; step++ {
		base := startDate
		if monthsRule != "" {
			base = now
		}
		curMonthTime := time.Date(base.Year(), base.Month(), 1, 0, 0, 0, 0, loc).AddDate(0, step, 0)
		curMonth := int(curMonthTime.Month())
		curYear := curMonthTime.Year()

		if len(months) > 0 && !containsInt(months, curMonth) {
			continue
		}

		monthLastDay := time.Date(curYear, curMonthTime.Month()+1, 0, 0, 0, 0, 0, loc).Day()
		for _, d := range days {
			var dayNum int
			switch d {
			case -1:
				dayNum = monthLastDay
			case -2:
				if monthLastDay < 2 {
					continue
				}
				dayNum = monthLastDay - 1
			default:
				if d < 1 || d > monthLastDay {
					continue
				}
				dayNum = d
			}
			cand := time.Date(curYear, curMonthTime.Month(), dayNum, 0, 0, 0, 0, loc)
			if cand.After(limitBase) && (bestTime.IsZero() || cand.Before(bestTime)) {
				bestTime = cand
			}
		}
		if !bestTime.IsZero() {
			break
		}
	}

	if bestTime.IsZero() {
		return "", fmt.Errorf("date not found")
	}
	return bestTime.Format("20060102"), nil
}

// addOneYearWithLeap для добавления одного года к дате, учитывая високосные годы
func addOneYearWithLeap(d time.Time) time.Time {
	y := d.Year() + 1
	m := d.Month()
	day := d.Day()
	// если был 29 февраля, переместим на 1 марта
	if m == time.February && day == 29 {
		// если следующий год не високосный
		if !isLeap(y) {
			return time.Date(y, time.March, 1, 0, 0, 0, 0, d.Location())
		}
	}
	return time.Date(y, m, day, 0, 0, 0, 0, d.Location())
}

// isLeap проверка является ли год високосным
func isLeap(y int) bool {
	if y%400 == 0 {
		return true
	}
	if y%100 == 0 {
		return false
	}
	return y%4 == 0
}

// isValidMonthDayToken проверяет, является ли переданное значение допустимым для дня месяца
func isValidMonthDayToken(v int) bool {
	if v == -1 || v == -2 {
		return true
	}
	return v >= 1 && v <= 31
}

// containsInt проверяет, содержится ли заданное целое число x в срезе arr
func containsInt(arr []int, x int) bool {
	for _, v := range arr {
		if v == x {
			return true
		}
	}
	return false
}

// isMonthToken для проверки состоит ли строка s только из цифр, запятых или дефисов
func isMonthToken(s string) bool {
	for _, r := range s {
		if (r >= '0' && r <= '9') || r == ',' || r == '-' {
			continue
		}
		return false
	}
	return true
}
