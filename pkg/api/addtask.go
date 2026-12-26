package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"FinalWork/pkg/db"
)

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if task.Title == "" {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "empty title"})
		return
	}
	err = checkDate(&task)
	if err != nil {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	id, err := db.AddTask(&task)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	writeJson(w, http.StatusOK, map[string]string{"id": strconv.FormatInt(id, 10)})
}

func writeJson(w http.ResponseWriter, code int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Print(err)
	}
}

func writeInternalError(w http.ResponseWriter, err error) {
	log.Print(err)
	writeJson(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
}

func writeTaskError(w http.ResponseWriter, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		writeJson(w, http.StatusNotFound, map[string]string{"error": "task not found"})
		return
	}
	writeInternalError(w, err)
}

func checkDate(task *db.Task) error {
	now := time.Now()
	if task.Date == "" {
		task.Date = now.Format(db.DateLayout)
	}
	t, err := time.Parse(db.DateLayout, task.Date)
	if err != nil {
		return err
	}
	var next string

	if task.Repeat != "" {
		next, err = NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return err
		}
	}
	if afterNow(now, t) {
		if task.Repeat == "" {
			task.Date = now.Format(db.DateLayout)
		} else {
			task.Date = next
		}
	}
	return nil
}
