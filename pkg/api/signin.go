package api

import (
	"encoding/json"
	"net/http"
	"os"
)

type SignInRequest struct {
	Password string `json:"password"`
}

func signInHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req SignInRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}
	pass := os.Getenv("TODO_PASSWORD")
	if pass == "" || pass != req.Password {
		writeJson(w, map[string]string{"error": "incorrect password"})
		return
	}
	token, err := createToken(pass)
	if err != nil {
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}
	writeJson(w, map[string]string{"token": token})
}
