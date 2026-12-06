// validating data
package main

import (
	"fmt"
	"net/mail"
	"strings"
)

// проверяет поля пользователя перед сохранением
func validateUser(u User) error {
	if strings.TrimSpace(u.Name) == "" {
		return &APIError{
			Status:  400,
			Code:    "invalid_input",
			Message: "поле name обязательно и не должно быть пустым",
			Details: map[string]string{"field": "name"},
		}
	}
	if _, err := mail.ParseAddress(u.Email); err != nil {
		return &APIError{
			Status:  400,
			Code:    "invalid_input",
			Message: "невалидный email",
			Details: map[string]string{"field": "email"},
		}
	}
	if u.Age < 0 || u.Age > 150 {
		return &APIError{
			Status:  400,
			Code:    "invalid_input",
			Message: "age должен быть в диапазоне 0..150",
			Details: map[string]string{"field": "age", "value": fmt.Sprint(u.Age)},
		}
	}
	return nil
}
