// used handlers
package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
)

// группирует зависимости (store).
type Handlers struct {
	store *Store
}

func NewHandlers(s *Store) *Handlers {
	return &Handlers{store: s}
}

// GET /users?page=&limit=&name=&min_age=&max_age=
func (h *Handlers) ListUsers(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	page := parseIntDefault(q.Get("page"), 1)
	limit := parseIntDefault(q.Get("limit"), 10)
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	f := ListFilter{
		Name:   q.Get("name"),
		MinAge: parseIntDefault(q.Get("min_age"), 0),
		MaxAge: parseIntDefault(q.Get("max_age"), 0),
		Page:   page,
		Limit:  limit,
	}

	users, total, err := h.store.List(f)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"users": users,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

// GET /users/{id}
func (h *Handlers) GetUser(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	u, err := h.store.Get(id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, u)
}

// POST /users
func (h *Handlers) CreateUser(w http.ResponseWriter, r *http.Request) {
	var input User
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, &APIError{
			Status:  400,
			Code:    "invalid_json",
			Message: "не удалось разобрать JSON: " + err.Error(),
		})
		return
	}
	if err := validateUser(input); err != nil {
		writeError(w, err)
		return
	}
	created, err := h.store.Create(input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// PUT /users/{id}
func (h *Handlers) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	var input User
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, &APIError{
			Status:  400,
			Code:    "invalid_json",
			Message: "не удалось разобрать JSON: " + err.Error(),
		})
		return
	}
	if err := validateUser(input); err != nil {
		writeError(w, err)
		return
	}
	updated, err := h.store.Update(id, input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

// DELETE /users/{id}
func (h *Handlers) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	if err := h.store.Delete(id); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent) // 204 — тело не нужно
}

// helpers

// достаёт {id} из пути, валидирует
func parseID(r *http.Request) (int, error) {
	raw := r.PathValue("id")
	id, err := strconv.Atoi(raw)
	if err != nil || id <= 0 {
		return 0, &APIError{
			Status:  400,
			Code:    "invalid_id",
			Message: "id должен быть положительным целым",
		}
	}
	return id, nil
}

func parseIntDefault(s string, def int) int {
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}

var _ = errors.Is
