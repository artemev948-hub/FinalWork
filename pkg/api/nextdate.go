package api

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"FinalWork/pkg/db"
)

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	date, err := time.Parse(db.DateLayout, dstart)
	if err != nil {
		return "", err
	}
	if repeat == "" {
		return "", errors.New("empty repeat")
	}
	parts := strings.Split(repeat, " ")

	switch parts[0] {
	case "d":
		if len(parts) != 2 {
			return "", errors.New("invalid day rule")
		}
		interval, err := strconv.Atoi(parts[1])
		if err != nil {
			return "", err
		}
		if interval < 1 || interval > 400 {
			return "", errors.New("invalid interval")
		}
		for {
			date = date.AddDate(0, 0, interval)
			if afterNow(date, now) {
				break
			}
		}

	case "y":
		if len(parts) != 1 {
			return "", errors.New("invalid year rule")
		}
		for {
			date = date.AddDate(1, 0, 0)
			if afterNow(date, now) {
				break
			}
		}
	case "w":
		if len(parts) != 2 {
			return "", errors.New("invalid week rule")
		}
		days := strings.Split(parts[1], ",")
		var weekdays [8]bool
		for _, day := range days {
			dayNumber, err := strconv.Atoi(day)
			if err != nil {
				return "", err
			}
			if dayNumber < 1 || dayNumber > 7 {
				return "", errors.New("invalid weekday")
			}
			weekdays[dayNumber] = true
		}
		for {
			date = date.AddDate(0, 0, 1)

			weekday := int(date.Weekday())
			if weekday == 0 {
				weekday = 7
			}
			if afterNow(date, now) && weekdays[weekday] {
				break
			}
		}
	case "m":
		return nextMonthDate(now, date, parts)
	default:
		return "", errors.New("invalid repeat")
	}
	return date.Format(db.DateLayout), nil
}

// nextMonthDate ищет ближайшую подходящую дату по правилу m.
// -1 означает последний день месяца, -2 — предпоследний.
// Если месяцы не указаны, проверяются все месяцы года.
func nextMonthDate(now, date time.Time, parts []string) (string, error) {
	if len(parts) < 2 || len(parts) > 3 {
		return "", errors.New("invalid month rule")
	}
	days := strings.Split(parts[1], ",")
	var monthDays [32]bool
	var months [13]bool
	var lastDay bool
	var secondLastDay bool
	for _, day := range days {
		dayNumber, err := strconv.Atoi(day)
		if err != nil {
			return "", err
		}
		switch dayNumber {
		case -1:
			lastDay = true
		case -2:
			secondLastDay = true
		default:
			if dayNumber < 1 || dayNumber > 31 {
				return "", errors.New("invalid month day")
			}
			monthDays[dayNumber] = true
		}
	}
	if len(parts) == 3 {
		monthList := strings.Split(parts[2], ",")

		for _, month := range monthList {
			monthNumber, err := strconv.Atoi(month)
			if err != nil {
				return "", err
			}
			if monthNumber < 1 || monthNumber > 12 {
				return "", errors.New("invalid month")
			}
			months[monthNumber] = true
		}
	} else {
		for i := 1; i <= 12; i++ {
			months[i] = true
		}
	}

	if afterNow(now, date) {
		date = now
	}

	for i := 0; i < 366*8; i++ {
		date = date.AddDate(0, 0, 1)

		if !months[int(date.Month())] {
			continue
		}

		isLastDay := date.AddDate(0, 0, 1).Day() == 1
		isSecondLastDay := date.AddDate(0, 0, 2).Day() == 1

		if monthDays[date.Day()] ||
			(lastDay && isLastDay) ||
			(secondLastDay && isSecondLastDay) {
			return date.Format(db.DateLayout), nil
		}
	}

	return "", errors.New("no matching date")
}

func afterNow(date, now time.Time) bool {
	return date.Format(db.DateLayout) > now.Format(db.DateLayout)
}

func nextDayHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	nowStr := r.FormValue("now")
	date := r.FormValue("date")
	repeat := r.FormValue("repeat")

	now := time.Now()

	if nowStr != "" {
		parsedNow, err := time.Parse(db.DateLayout, nowStr)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		now = parsedNow
	}
	nextDate, err := NextDate(now, date, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if _, err := w.Write([]byte(nextDate)); err != nil {
		log.Print(err)
	}
}
