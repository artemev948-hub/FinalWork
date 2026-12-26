package api

import (
	"net/http"

	"FinalWork/pkg/db"
)

const tasksLimit = 50

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeJson(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	search := r.URL.Query().Get("search")
	tasks, err := db.Tasks(tasksLimit, search)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	writeJson(w, http.StatusOK, TasksResp{Tasks: tasks})
}
