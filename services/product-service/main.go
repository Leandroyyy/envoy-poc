package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"
)

type Product struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	Stock int     `json:"stock"`
}

type Response struct {
	Service   string      `json:"service"`
	Instance  string      `json:"instance"`
	Data      interface{} `json:"data"`
	Timestamp time.Time   `json:"timestamp"`
}

var products = []Product{
	{ID: 1, Name: "Notebook", Price: 3500.00, Stock: 15},
	{ID: 2, Name: "Mouse", Price: 85.00, Stock: 50},
	{ID: 3, Name: "Teclado", Price: 250.00, Stock: 30},
	{ID: 4, Name: "Monitor", Price: 1200.00, Stock: 10},
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8003"
	}

	instanceName := os.Getenv("INSTANCE_NAME")
	if instanceName == "" {
		instanceName = "product-service-" + port
	}

	http.HandleFunc("/products", func(w http.ResponseWriter, r *http.Request) {
		// Simula algum processamento
		time.Sleep(30 * time.Millisecond)

		w.Header().Set("Content-Type", "application/json")
		response := Response{
			Service:   "product-service",
			Instance:  instanceName,
			Data:      products,
			Timestamp: time.Now(),
		}
		json.NewEncoder(w).Encode(response)
		log.Printf("[%s] Handled /products request", instanceName)
	})

	http.HandleFunc("/products/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		response := map[string]string{
			"status":   "healthy",
			"service":  "product-service",
			"instance": instanceName,
		}
		json.NewEncoder(w).Encode(response)
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		response := map[string]string{
			"message":  "Product Service - Use /products or /products/health",
			"instance": instanceName,
		}
		json.NewEncoder(w).Encode(response)
	})

	log.Printf("🚀 Product Service [%s] starting on port %s", instanceName, port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
