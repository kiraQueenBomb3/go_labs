// task 4, http-server
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

const addr = ":8080"

// Payload — структура для POST /data.
type Payload struct {
	Name    string `json:"name"`
	Age     int    `json:"age"`
	Comment string `json:"comment,omitempty"`
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/hello", helloHandler)
	mux.HandleFunc("/data", dataHandler)

	server := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("HTTP-сервер слушает http://localhost%s", addr)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("ListenAndServe: %v", err)
	}
}

// GET /hello → приветствие.
func helloHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "метод не поддерживается, нужен GET", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintln(w, "Привет, мир!")
}

// POST /data → принимает JSON, выводит в консоль, отвечает JSON.
func dataHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "метод не поддерживается, нужен POST", http.StatusMethodNotAllowed)
		return
	}

	var p Payload
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, "невалидный JSON: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	log.Printf("POST /data: name=%q age=%d comment=%q", p.Name, p.Age, p.Comment)

	// отвечаем JSON-подтверждением
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
		"echo":   fmt.Sprintf("принято: %s, %d лет", p.Name, p.Age),
	})
}
