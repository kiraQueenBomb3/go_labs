// starting server
package main

import (
	"log"
	"net/http"
	"time"
)

const (
	addr   = ":8080"
	dbPath = "data.db"
)

func main() {
	db, err := OpenDB(dbPath)
	if err != nil {
		log.Fatalf("открытие БД: %v", err)
	}
	defer db.Close()
	log.Printf("БД подключена: %s", dbPath)

	store := NewStore(db)
	h := NewHandlers(store)
	router := NewRouter(h)

	server := &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("REST API слушает http://localhost%s", addr)
	log.Println("маршруты: GET/POST /users, GET/PUT/DELETE /users/{id}, GET /health")
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("ListenAndServe: %v", err)
	}
}
