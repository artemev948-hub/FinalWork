package api

import (
	"net/http"

	"FinalWork/pkg/db"
)

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")

	if id == "" {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "empty id"})
		return
	}
	err := db.DeleteTask(id)
	if err != nil {
		writeTaskError(w, err)
		return
	}
	writeJson(w, http.StatusOK, map[string]string{})
}
