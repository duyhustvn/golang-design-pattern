package mid

import (
	"fmt"
	"net/http"
)

func Auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")
		if token != "secret_token" {
			http.Error(w, "Error: invalid token", http.StatusUnauthorized)
			return
		}

		fmt.Println("Authentication success")
		next(w, r)
	}
}
