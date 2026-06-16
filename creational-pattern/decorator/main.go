package main

import (
	mid "decorator/middleware"
	"fmt"
	"net/http"
	"time"
)

func getUserProfile(w http.ResponseWriter, r *http.Request) {
	time.Sleep(1 * time.Second)
	fmt.Fprintln(w, "Get User Profile success")
}

func main() {
	http.HandleFunc("/", mid.LogRequestResponse(mid.Auth(getUserProfile)))

	fmt.Println("Server is running at 8081")
	// curl http://localhost:8081 -H "Authorization: secret_token"
	// curl http://localhost:8081
	http.ListenAndServe(":8081", nil)
}
