// working with users
package main

import (
	"database/sql"
	"errors"
	"fmt"
)

// модель пользователя.
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

// слой работы с БД.
type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

// создаёт пользователя, возвращает его с присвоенным ID.
func (s *Store) Create(u User) (User, error) {
	res, err := s.db.Exec(
		`INSERT INTO users (name, email, age) VALUES (?, ?, ?)`,
		u.Name, u.Email, u.Age,
	)
	if err != nil {
		// уникальность email — отдельная ошибка
		if isUniqueViolation(err) {
			return User{}, &APIError{
				Status:  409,
				Code:    "email_taken",
				Message: "пользователь с таким email уже существует",
			}
		}
		return User{}, fmt.Errorf("insert user: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return User{}, fmt.Errorf("last insert id: %w", err)
	}
	u.ID = int(id)
	return u, nil
}

// возвращает пользователя по ID или APIError 404
func (s *Store) Get(id int) (User, error) {
	var u User
	err := s.db.QueryRow(
		`SELECT id, name, email, age FROM users WHERE id = ?`, id,
	).Scan(&u.ID, &u.Name, &u.Email, &u.Age)

	if errors.Is(err, sql.ErrNoRows) {
		return User{}, &APIError{
			Status:  404,
			Code:    "not_found",
			Message: fmt.Sprintf("пользователь с id=%d не найден", id),
		}
	}
	if err != nil {
		return User{}, fmt.Errorf("select user: %w", err)
	}
	return u, nil
}

// заменяет поля пользователя (PUT), возвращает обновлённую модель
func (s *Store) Update(id int, u User) (User, error) {
	res, err := s.db.Exec(
		`UPDATE users SET name = ?, email = ?, age = ? WHERE id = ?`,
		u.Name, u.Email, u.Age, id,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return User{}, &APIError{
				Status:  409,
				Code:    "email_taken",
				Message: "пользователь с таким email уже существует",
			}
		}
		return User{}, fmt.Errorf("update user: %w", err)
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return User{}, &APIError{
			Status:  404,
			Code:    "not_found",
			Message: fmt.Sprintf("пользователь с id=%d не найден", id),
		}
	}
	u.ID = id
	return u, nil
}

// удаляет пользователя по ID
func (s *Store) Delete(id int) error {
	res, err := s.db.Exec(`DELETE FROM users WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return &APIError{
			Status:  404,
			Code:    "not_found",
			Message: fmt.Sprintf("пользователь с id=%d не найден", id),
		}
	}
	return nil
}

// параметры фильтрации и пагинации
type ListFilter struct {
	Name   string
	MinAge int
	MaxAge int
	Page   int
	Limit  int
}

// возвращает список пользователей + общее количество для пагинации
func (s *Store) List(f ListFilter) ([]User, int, error) {
	// WHERE собираем динамически
	where := "WHERE 1=1"
	args := []any{}

	if f.Name != "" {
		where += " AND name LIKE ?"
		args = append(args, "%"+f.Name+"%")
	}
	if f.MinAge > 0 {
		where += " AND age >= ?"
		args = append(args, f.MinAge)
	}
	if f.MaxAge > 0 {
		where += " AND age <= ?"
		args = append(args, f.MaxAge)
	}

	// общее количество (без LIMIT/OFFSET) — для "total" в ответе
	var total int
	countQuery := "SELECT COUNT(*) FROM users " + where
	if err := s.db.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count users: %w", err)
	}

	// сама страница
	offset := (f.Page - 1) * f.Limit
	query := "SELECT id, name, email, age FROM users " + where + " ORDER BY id LIMIT ? OFFSET ?"
	args = append(args, f.Limit, offset)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("select users: %w", err)
	}
	defer rows.Close()

	users := make([]User, 0, f.Limit)
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Age); err != nil {
			return nil, 0, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("rows iter: %w", err)
	}
	return users, total, nil
}

// грубая проверка на UNIQUE constraint из SQLite.
func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return containsAny(msg, "UNIQUE constraint failed", "constraint failed: UNIQUE")
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if len(sub) > 0 && len(s) >= len(sub) {
			for i := 0; i+len(sub) <= len(s); i++ {
				if s[i:i+len(sub)] == sub {
					return true
				}
			}
		}
	}
	return false
}
