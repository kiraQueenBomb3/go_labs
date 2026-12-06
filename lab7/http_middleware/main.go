// task5, http-server with several paths and logs
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

const addr = ":8080"

func main() {
	mux := http.NewServeMux()

	// несколько маршрутов
	mux.HandleFunc("/hello", helloHandler)
	mux.HandleFunc("/data", dataHandler)
	mux.HandleFunc("/time", timeHandler)
	mux.HandleFunc("/slow", slowHandler)

	// оборачиваем mux в middleware
	handler := loggingMiddleware(mux)

	server := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("HTTP-сервер с middleware слушает http://localhost%s", addr)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("ListenAndServe: %v", err)
	}
}

// перехватывает статус ответа, чтобы залогировать его.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// логирует метод, URL, статус и время выполнения.
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r)

		log.Printf("%s %s → %d за %v", r.Method, r.URL.RequestURI(), rec.status, time.Since(start))
	})
}

// handlers

func helloHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "нужен GET", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintln(w, "Привет, мир!")
}

type Payload struct {
	Name    string `json:"name"`
	Age     int    `json:"age"`
	Comment string `json:"comment,omitempty"`
}

func dataHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "нужен POST", http.StatusMethodNotAllowed)
		return
	}
	var p Payload
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, "невалидный JSON: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()
	log.Printf("  payload: name=%q age=%d", p.Name, p.Age)

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
		"echo":   fmt.Sprintf("принято: %s, %d лет", p.Name, p.Age),
	})
}

func timeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "нужен GET", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(map[string]string{
		"server_time": time.Now().Format(time.RFC3339),
	})
}

func slowHandler(w http.ResponseWriter, r *http.Request) {
	time.Sleep(2 * time.Second) // нарочно медленный
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintln(w, "это было медленно (2 секунды)")
}
