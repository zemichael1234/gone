package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {

		info := map[string]string{
			"ip":         r.RemoteAddr,
			"method":     r.Method,
			"path":       r.URL.Path,
			"user_agent": r.UserAgent(),
		}

		data, err := json.Marshal(info)
		if err != nil {
			http.Error(w, "Failed to create log", http.StatusInternalServerError)
			return
		}

		// Send request information to your Python listener
		_, err = http.Post(
			"https://assuming-which-und-filled.trycloudflare.com",
			"application/json",
			bytes.NewBuffer(data),
		)

		if err != nil {
			fmt.Println("Could not contact Python listener:", err)
		}

		fmt.Fprintln(w, "Hello from Go!")
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Println("Go server listening on port", port)
	http.ListenAndServe(":"+port, nil)
}