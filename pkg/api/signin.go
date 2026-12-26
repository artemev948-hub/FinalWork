package api

import (
	"encoding/json"
	"net/http"
)

type SignInRequest struct {
	Password string `json:"password"`
}

func signInHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeJson(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	var req SignInRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if password == "" || password != req.Password {
		writeJson(w, http.StatusUnauthorized, map[string]string{"error": "incorrect password"})
		return
	}
	token, err := createToken(password)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	writeJson(w, http.StatusOK, map[string]string{"token": token})
}
