package main

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var jwtKey = []byte("my_super_secret_key_123")

type User struct {
	Username string `json:"username"`
	Password string `json:"password,omitempty"`
	Role     string `json:"role"`
}

type Item struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Owner string `json:"owner"`
}

var (
	users  = make(map[string]User)
	items  = make(map[int]Item)
	mu     sync.Mutex
	nextID = 1

	// Хранилище сессий: SessionID -> {Username, CSRFToken}
	sessions = make(map[string]map[string]string)
)

// Структура для сохранения в файл
type DB struct {
	Users  map[string]User `json:"users"`
	Items  map[int]Item    `json:"items"`
	NextID int             `json:"next_id"`
}

// Сохранение в файл
func saveDB() {
	db := DB{Users: users, Items: items, NextID: nextID}
	data, _ := json.MarshalIndent(db, "", "  ")
	os.WriteFile("db.json", data, 0644)
}

// Загрузка из файла
func loadDB() {
	file, err := os.ReadFile("db.json")
	if err == nil {
		var db DB
		if json.Unmarshal(file, &db) == nil {
			users = db.Users
			items = db.Items
			nextID = db.NextID
			return
		}
	}
	// Если файла нет, создаем дефолтных пользователей
	hashedAdmin, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	users["admin"] = User{Username: "admin", Password: string(hashedAdmin), Role: "admin"}

	hashedUser, _ := bcrypt.GenerateFromPassword([]byte("user123"), bcrypt.DefaultCost)
	users["user"] = User{Username: "user", Password: string(hashedUser), Role: "user"}

	saveDB()
}

func sendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func sendError(w http.ResponseWriter, status int, message string) {
	sendJSON(w, status, map[string]string{"error": message})
}

// МИДЛВАРЫ

func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			sendError(w, http.StatusUnauthorized, "Требуется токен")
			return
		}

		tokenString := strings.Replace(authHeader, "Bearer ", "", 1)
		claims := &jwt.RegisteredClaims{}
		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			return jwtKey, nil
		})

		if err != nil || !token.Valid {
			sendError(w, http.StatusUnauthorized, "Невалидный токен")
			return
		}
		r.Header.Set("X-User", claims.Subject)
		next(w, r)
	}
}

func adminOnly(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		username := r.Header.Get("X-User")
		user, exists := users[username]
		if !exists || user.Role != "admin" {
			sendError(w, http.StatusForbidden, "Доступ только для администратора")
			return
		}
		next(w, r)
	}
}

func csrfMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodDelete {
			csrfHeader := r.Header.Get("X-CSRF-Token")
			sessionCookie, err := r.Cookie("session_id")

			if err != nil || csrfHeader == "" {
				sendError(w, http.StatusForbidden, "CSRF-токен или сессия отсутствуют")
				return
			}

			mu.Lock()
			sessionData, exists := sessions[sessionCookie.Value]
			mu.Unlock()

			if !exists || sessionData["csrf"] != csrfHeader {
				sendError(w, http.StatusForbidden, "Неверный CSRF-токен")
				return
			}
		}
		next(w, r)
	}
}

//ХЕНДЛЕРЫ

func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		return
	}
	var creds User
	json.NewDecoder(r.Body).Decode(&creds)

	mu.Lock()
	user, exists := users[creds.Username]
	mu.Unlock()

	if !exists || bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(creds.Password)) != nil {
		sendError(w, http.StatusUnauthorized, "Неверный логин или пароль")
		return
	}

	expirationTime := time.Now().Add(1 * time.Hour)
	claims := &jwt.RegisteredClaims{Subject: user.Username, ExpiresAt: jwt.NewNumericDate(expirationTime)}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString(jwtKey)

	sessionID := fmt.Sprintf("sess_%d", time.Now().UnixNano())
	csrfToken := fmt.Sprintf("csrf_%d", time.Now().UnixNano())

	mu.Lock()
	sessions[sessionID] = map[string]string{"username": user.Username, "csrf": csrfToken}
	mu.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		HttpOnly: true,
		Secure:   true,
		Path:     "/",
	})

	sendJSON(w, http.StatusOK, map[string]string{
		"token": tokenString,
		"csrf":  csrfToken,
		"role":  user.Role,
	})
}

func getItemsHandler(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	var list []Item
	for _, item := range items {
		list = append(list, item)
	}
	sendJSON(w, http.StatusOK, list)
}

func createItemHandler(w http.ResponseWriter, r *http.Request) {
	var item Item
	json.NewDecoder(r.Body).Decode(&item)

	mu.Lock()
	item.ID = nextID
	nextID++
	items[item.ID] = item
	saveDB() // Сохраняем!
	mu.Unlock()

	sendJSON(w, http.StatusCreated, item)
}

func updateItemHandler(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/items/"))
	var updated Item
	json.NewDecoder(r.Body).Decode(&updated)

	mu.Lock()
	defer mu.Unlock()
	if _, exists := items[id]; !exists {
		sendError(w, http.StatusNotFound, "Не найдено")
		return
	}
	updated.ID = id
	items[id] = updated
	saveDB() // Сохраняем!

	sendJSON(w, http.StatusOK, updated)
}

func deleteItemHandler(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/items/"))

	mu.Lock()
	defer mu.Unlock()
	if _, exists := items[id]; !exists {
		sendError(w, http.StatusNotFound, "Не найдено")
		return
	}
	delete(items, id)
	saveDB() // Сохраняем!

	sendJSON(w, http.StatusOK, map[string]string{"message": "Удалено"})
}

func main() {
	loadDB() // Загружаем при старте

	http.HandleFunc("/login", loginHandler)
	http.HandleFunc("/items", authMiddleware(getItemsHandler))
	http.HandleFunc("/items/create", authMiddleware(csrfMiddleware(createItemHandler)))

	http.HandleFunc("/items/", authMiddleware(csrfMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			adminOnly(updateItemHandler)(w, r)
		} else if r.Method == http.MethodDelete {
			adminOnly(deleteItemHandler)(w, r)
		} else {
			sendError(w, http.StatusMethodNotAllowed, "Метод не поддерживается")
		}
	})))

	cert, err := tls.LoadX509KeyPair("server.crt", "server.key")
	if err != nil {
		log.Fatalf("Ошибка загрузки ключей сервера: %v", err)
	}

	caCert, _ := os.ReadFile("server.crt")
	caCertPool := x509.NewCertPool()
	caCertPool.AppendCertsFromPEM(caCert)

	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{cert},
		ClientCAs:    caCertPool,
		ClientAuth:   tls.RequireAndVerifyClientCert,
	}

	server := &http.Server{
		Addr:      ":8443",
		TLSConfig: tlsConfig,
	}

	fmt.Println("🔒 Безопасный сервер запущен на https://localhost:8443")
	log.Fatal(server.ListenAndServeTLS("", ""))
}
