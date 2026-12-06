// unit-tests
package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// создаёт чистую БД в памяти и возвращает тестовый сервер.
func setupTest(t *testing.T) (*httptest.Server, *Store) {
	t.Helper()

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	if err := initSchema(db); err != nil {
		t.Fatalf("init schema: %v", err)
	}

	store := NewStore(db)
	h := NewHandlers(store)
	router := NewRouter(h)
	srv := httptest.NewServer(router)
	t.Cleanup(srv.Close)

	return srv, store
}

// хелпер: отправить запрос на тестовый сервер.
func send(t *testing.T, method, url string, body any) *http.Response {
	t.Helper()

	var buf *bytes.Buffer
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		buf = bytes.NewBuffer(raw)
	} else {
		buf = &bytes.Buffer{}
	}

	req, err := http.NewRequest(method, url, buf)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	return resp
}

// прочитать User из ответа.
func decodeUser(t *testing.T, resp *http.Response) User {
	t.Helper()
	defer resp.Body.Close()
	var u User
	if err := json.NewDecoder(resp.Body).Decode(&u); err != nil {
		t.Fatalf("decode user: %v", err)
	}
	return u
}

// POST /users

func TestCreateUser_Success(t *testing.T) {
	srv, _ := setupTest(t)

	resp := send(t, "POST", srv.URL+"/users", User{
		Name: "Alice", Email: "alice@example.com", Age: 30,
	})

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("ожидали 201, получили %d", resp.StatusCode)
	}

	u := decodeUser(t, resp)
	if u.ID == 0 {
		t.Errorf("ID должен быть присвоен, получили %d", u.ID)
	}
	if u.Name != "Alice" {
		t.Errorf("Name: ожидали Alice, получили %q", u.Name)
	}
	if u.Email != "alice@example.com" {
		t.Errorf("Email: ожидали alice@example.com, получили %q", u.Email)
	}
	if u.Age != 30 {
		t.Errorf("Age: ожидали 30, получили %d", u.Age)
	}
}

func TestCreateUser_EmptyName(t *testing.T) {
	srv, _ := setupTest(t)

	resp := send(t, "POST", srv.URL+"/users", User{
		Name: "", Email: "x@example.com", Age: 20,
	})
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("ожидали 400, получили %d", resp.StatusCode)
	}

	var apiErr APIError
	if err := json.NewDecoder(resp.Body).Decode(&apiErr); err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if apiErr.Code != "invalid_input" {
		t.Errorf("code: ожидали invalid_input, получили %q", apiErr.Code)
	}
}

func TestCreateUser_InvalidEmail(t *testing.T) {
	srv, _ := setupTest(t)

	resp := send(t, "POST", srv.URL+"/users", User{
		Name: "Bob", Email: "not-an-email", Age: 25,
	})
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("ожидали 400, получили %d", resp.StatusCode)
	}
}

func TestCreateUser_NegativeAge(t *testing.T) {
	srv, _ := setupTest(t)

	resp := send(t, "POST", srv.URL+"/users", User{
		Name: "Bob", Email: "bob@example.com", Age: -5,
	})
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("ожидали 400, получили %d", resp.StatusCode)
	}
}

func TestCreateUser_DuplicateEmail(t *testing.T) {
	srv, _ := setupTest(t)

	// первый — ок
	r1 := send(t, "POST", srv.URL+"/users", User{
		Name: "A", Email: "dup@example.com", Age: 20,
	})
	r1.Body.Close()
	if r1.StatusCode != http.StatusCreated {
		t.Fatalf("первый: ожидали 201, получили %d", r1.StatusCode)
	}

	// второй — конфликт
	r2 := send(t, "POST", srv.URL+"/users", User{
		Name: "B", Email: "dup@example.com", Age: 30,
	})
	defer r2.Body.Close()
	if r2.StatusCode != http.StatusConflict {
		t.Fatalf("ожидали 409, получили %d", r2.StatusCode)
	}
}

// GET /users/{id}

func TestGetUser_Success(t *testing.T) {
	srv, store := setupTest(t)

	created, err := store.Create(User{Name: "Alice", Email: "a@b.c", Age: 30})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	resp := send(t, "GET", fmt.Sprintf("%s/users/%d", srv.URL, created.ID), nil)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("ожидали 200, получили %d", resp.StatusCode)
	}

	u := decodeUser(t, resp)
	if u.ID != created.ID {
		t.Errorf("ID: ожидали %d, получили %d", created.ID, u.ID)
	}
}

func TestGetUser_NotFound(t *testing.T) {
	srv, _ := setupTest(t)

	resp := send(t, "GET", srv.URL+"/users/999", nil)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("ожидали 404, получили %d", resp.StatusCode)
	}
}

func TestGetUser_InvalidID(t *testing.T) {
	srv, _ := setupTest(t)

	resp := send(t, "GET", srv.URL+"/users/abc", nil)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("ожидали 400, получили %d", resp.StatusCode)
	}
}

// PUT /users/{id}

func TestUpdateUser_Success(t *testing.T) {
	srv, store := setupTest(t)

	created, _ := store.Create(User{Name: "Old", Email: "old@example.com", Age: 20})

	resp := send(t, "PUT", fmt.Sprintf("%s/users/%d", srv.URL, created.ID), User{
		Name: "New", Email: "new@example.com", Age: 25,
	})
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("ожидали 200, получили %d", resp.StatusCode)
	}

	u := decodeUser(t, resp)
	if u.Name != "New" || u.Email != "new@example.com" || u.Age != 25 {
		t.Errorf("не обновилось: %+v", u)
	}
}

func TestUpdateUser_NotFound(t *testing.T) {
	srv, _ := setupTest(t)

	resp := send(t, "PUT", srv.URL+"/users/999", User{
		Name: "X", Email: "x@example.com", Age: 20,
	})
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("ожидали 404, получили %d", resp.StatusCode)
	}
}

func TestUpdateUser_InvalidData(t *testing.T) {
	srv, store := setupTest(t)
	created, _ := store.Create(User{Name: "A", Email: "a@b.c", Age: 20})

	resp := send(t, "PUT", fmt.Sprintf("%s/users/%d", srv.URL, created.ID), User{
		Name: "", Email: "x@example.com", Age: 20,
	})
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("ожидали 400, получили %d", resp.StatusCode)
	}
}

// DELETE /users/{id}

func TestDeleteUser_Success(t *testing.T) {
	srv, store := setupTest(t)
	created, _ := store.Create(User{Name: "A", Email: "a@b.c", Age: 20})

	resp := send(t, "DELETE", fmt.Sprintf("%s/users/%d", srv.URL, created.ID), nil)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("ожидали 204, получили %d", resp.StatusCode)
	}

	// проверяем, что действительно удалён
	_, err := store.Get(created.ID)
	if err == nil {
		t.Error("пользователь должен был быть удалён")
	}
}

func TestDeleteUser_NotFound(t *testing.T) {
	srv, _ := setupTest(t)

	resp := send(t, "DELETE", srv.URL+"/users/999", nil)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("ожидали 404, получили %d", resp.StatusCode)
	}
}

// GET /users — список, пагинация, фильтрация

func TestListUsers_Pagination(t *testing.T) {
	srv, store := setupTest(t)

	for i := 1; i <= 5; i++ {
		_, err := store.Create(User{
			Name:  fmt.Sprintf("User%d", i),
			Email: fmt.Sprintf("u%d@example.com", i),
			Age:   20 + i,
		})
		if err != nil {
			t.Fatalf("create %d: %v", i, err)
		}
	}

	// страница 1, limit=2 → должны быть User1, User2, total=5
	resp := send(t, "GET", srv.URL+"/users?page=1&limit=2", nil)
	defer resp.Body.Close()

	var result struct {
		Users []User `json:"users"`
		Total int    `json:"total"`
		Page  int    `json:"page"`
		Limit int    `json:"limit"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if result.Total != 5 {
		t.Errorf("total: ожидали 5, получили %d", result.Total)
	}
	if len(result.Users) != 2 {
		t.Errorf("на странице: ожидали 2, получили %d", len(result.Users))
	}
	if result.Page != 1 || result.Limit != 2 {
		t.Errorf("page/limit: ожидали 1/2, получили %d/%d", result.Page, result.Limit)
	}
}

func TestListUsers_FilterByName(t *testing.T) {
	srv, store := setupTest(t)

	store.Create(User{Name: "Alice", Email: "a@b.c", Age: 30})
	store.Create(User{Name: "Bob", Email: "b@b.c", Age: 25})
	store.Create(User{Name: "Alicia", Email: "al@b.c", Age: 28})

	resp := send(t, "GET", srv.URL+"/users?name=Ali", nil)
	defer resp.Body.Close()

	var result struct {
		Users []User `json:"users"`
		Total int    `json:"total"`
	}
	json.NewDecoder(resp.Body).Decode(&result)

	if result.Total != 2 {
		t.Errorf("ожидали 2 (Alice, Alicia), получили %d", result.Total)
	}
}

func TestListUsers_FilterByAge(t *testing.T) {
	srv, store := setupTest(t)

	store.Create(User{Name: "A", Email: "a@b.c", Age: 18})
	store.Create(User{Name: "B", Email: "b@b.c", Age: 25})
	store.Create(User{Name: "C", Email: "c@b.c", Age: 40})

	resp := send(t, "GET", srv.URL+"/users?min_age=20&max_age=30", nil)
	defer resp.Body.Close()

	var result struct {
		Users []User `json:"users"`
		Total int    `json:"total"`
	}
	json.NewDecoder(resp.Body).Decode(&result)

	if result.Total != 1 {
		t.Errorf("ожидали 1 (только B), получили %d", result.Total)
	}
	if len(result.Users) == 1 && result.Users[0].Name != "B" {
		t.Errorf("ожидали B, получили %q", result.Users[0].Name)
	}
}

// healthcheck + невалидный JSON

func TestHealth(t *testing.T) {
	srv, _ := setupTest(t)

	resp := send(t, "GET", srv.URL+"/health", nil)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("ожидали 200, получили %d", resp.StatusCode)
	}
}

func TestCreateUser_InvalidJSON(t *testing.T) {
	srv, _ := setupTest(t)

	// шлём руками битый JSON
	req, _ := http.NewRequest("POST", srv.URL+"/users", strings.NewReader(`{bad json`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("ожидали 400, получили %d", resp.StatusCode)
	}
}
