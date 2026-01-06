package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type Response struct {
	Service   string      `json:"service"`
	Instance  string      `json:"instance"`
	Data      interface{} `json:"data"`
	Timestamp time.Time   `json:"timestamp"`
}

var users = []User{
	{ID: 1, Name: "Alice Silva", Email: "alice@example.com"},
	{ID: 2, Name: "Bob Santos", Email: "bob@example.com"},
	{ID: 3, Name: "Carol Oliveira", Email: "carol@example.com"},
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8001"
	}

	instanceName := os.Getenv("INSTANCE_NAME")
	if instanceName == "" {
		instanceName = "user-service-" + port
	}

	http.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		// Simula algum processamento
		time.Sleep(50 * time.Millisecond)

		w.Header().Set("Content-Type", "application/json")
		response := Response{
			Service:   "user-service",
			Instance:  instanceName,
			Data:      users,
			Timestamp: time.Now(),
		}
		json.NewEncoder(w).Encode(response)
		log.Printf("[%s] Handled /users request", instanceName)
	})

	http.HandleFunc("/users/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		response := map[string]string{
			"status":   "healthy",
			"service":  "user-service",
			"instance": instanceName,
		}
		json.NewEncoder(w).Encode(response)
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		response := map[string]string{
			"message":  "User Service - Use /users or /users/health",
			"instance": instanceName,
		}
		json.NewEncoder(w).Encode(response)
	})

	log.Printf("🚀 User Service [%s] starting on port %s", instanceName, port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
