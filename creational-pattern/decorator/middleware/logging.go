package mid

import (
	"fmt"
	"net/http"
	"time"
)

func LogRequestResponse(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next(w, r)
		duration := time.Since(start)
		fmt.Printf("Duration: %v\n", duration)
	}
}
