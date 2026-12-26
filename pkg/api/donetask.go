package api

import (
	"net/http"
	"time"

	"FinalWork/pkg/db"
)

func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeJson(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	id := r.URL.Query().Get("id")

	if id == "" {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "empty id"})
		return
	}
	task, err := db.GetTask(id)
	if err != nil {
		writeTaskError(w, err)
		return
	}

	if task.Repeat == "" {
		err = db.DeleteTask(id)
		if err != nil {
			writeTaskError(w, err)
			return
		}
	} else {
		next, err := NextDate(time.Now(), task.Date, task.Repeat)
		if err != nil {
			writeInternalError(w, err)
			return
		}
		err = db.UpdateDate(next, id)
		if err != nil {
			writeTaskError(w, err)
			return
		}
	}
	writeJson(w, http.StatusOK, map[string]string{})
}
