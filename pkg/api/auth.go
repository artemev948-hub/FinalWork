package api

import "net/http"

func auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if password != "" {
			cookie, err := r.Cookie("token")
			if err != nil {
				writeJson(w, http.StatusUnauthorized, map[string]string{"error": "Authentication required"})
				return
			}
			valid := validateToken(cookie.Value, password)
			if !valid {
				writeJson(w, http.StatusUnauthorized, map[string]string{"error": "Authentication required"})
				return
			}
		}
		next(w, r)
	}
}
