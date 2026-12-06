package main

import (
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
)

type DB struct {
	Users  map[string]User `json:"users"`
	Items  map[int]Item    `json:"items"`
	NextID int             `json:"next_id"`
}

func saveDB() {
	db := DB{Users: users, Items: items, NextID: nextID}
	data, _ := json.MarshalIndent(db, "", "  ")
	os.WriteFile("db.json", data, 0644)
}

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
	// Создаем дефолтного юзера
	hashed, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	users["admin"] = User{Username: "admin", Password: string(hashed)}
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

func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			sendError(w, http.StatusUnauthorized, "Требуется токен авторизации")
			return
		}

		tokenString := strings.Replace(authHeader, "Bearer ", "", 1)
		claims := &jwt.RegisteredClaims{}

		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			return jwtKey, nil
		})

		if err != nil || !token.Valid {
			sendError(w, http.StatusUnauthorized, "Невалидный или истекший токен")
			return
		}

		r.Header.Set("X-User", claims.Subject)
		next(w, r)
	}
}

func pingHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("pong"))
}

func registerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		return
	}
	var u User
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		sendError(w, http.StatusBadRequest, "Неверный формат JSON")
		return
	}

	mu.Lock()
	defer mu.Unlock()
	if _, exists := users[u.Username]; exists {
		sendError(w, http.StatusConflict, "Пользователь уже существует")
		return
	}

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	u.Password = string(hashedPassword)
	users[u.Username] = u
	saveDB()

	sendJSON(w, http.StatusCreated, map[string]string{"message": "Пользователь создан"})
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		return
	}
	var creds User
	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		sendError(w, http.StatusBadRequest, "Неверный формат JSON")
		return
	}

	mu.Lock()
	user, exists := users[creds.Username]
	mu.Unlock()

	if !exists || bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(creds.Password)) != nil {
		sendError(w, http.StatusUnauthorized, "Неверный логин или пароль")
		return
	}

	expirationTime := time.Now().Add(1 * time.Hour)
	claims := &jwt.RegisteredClaims{
		Subject:   user.Username,
		ExpiresAt: jwt.NewNumericDate(expirationTime),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString(jwtKey)

	sendJSON(w, http.StatusOK, map[string]string{"token": tokenString})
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
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		sendError(w, http.StatusBadRequest, "Неверный формат JSON")
		return
	}
	mu.Lock()
	item.ID = nextID
	nextID++
	items[item.ID] = item
	saveDB()
	mu.Unlock()
	sendJSON(w, http.StatusCreated, item)
}

func updateItemHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/items/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		sendError(w, http.StatusBadRequest, "Неверный ID")
		return
	}

	var updated Item
	if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
		sendError(w, http.StatusBadRequest, "Неверный формат JSON")
		return
	}

	mu.Lock()
	defer mu.Unlock()
	if _, exists := items[id]; !exists {
		sendError(w, http.StatusNotFound, "Элемент не найден")
		return
	}

	updated.ID = id
	items[id] = updated
	saveDB()
	sendJSON(w, http.StatusOK, updated)
}

func deleteItemHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/items/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		sendError(w, http.StatusBadRequest, "Неверный ID")
		return
	}

	mu.Lock()
	defer mu.Unlock()
	if _, exists := items[id]; !exists {
		sendError(w, http.StatusNotFound, "Элемент не найден")
		return
	}

	delete(items, id)
	saveDB()
	sendJSON(w, http.StatusOK, map[string]string{"message": "Элемент удален"})
}

func main() {
	loadDB()

	http.HandleFunc("/ping", pingHandler)
	http.HandleFunc("/register", registerHandler)
	http.HandleFunc("/login", loginHandler)

	http.HandleFunc("/items", authMiddleware(getItemsHandler))
	http.HandleFunc("/items/create", authMiddleware(createItemHandler))

	http.HandleFunc("/items/", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			updateItemHandler(w, r)
		} else if r.Method == http.MethodDelete {
			deleteItemHandler(w, r)
		} else {
			sendError(w, http.StatusMethodNotAllowed, "Метод не поддерживается")
		}
	}))

	fmt.Println("Сервер запущен на порту :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
