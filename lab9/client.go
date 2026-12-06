package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

// Глобальная переменная для хранения токена (сессии)
var authToken string

// Хелпер для чтения ввода
func readInput(prompt string) string {
	fmt.Print(prompt)
	reader := bufio.NewReader(os.Stdin)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}

// Проверка доступности сервера
func checkServer() bool {
	resp, err := http.Get("http://localhost:8080/ping")
	if err != nil {
		fmt.Println("❌ ОШИБКА: Сервер недоступен! Запустите server.go")
		return false
	}
	defer resp.Body.Close()
	return true
}

func main() {
	if !checkServer() {
		return // Дропаем клиент, если сервера нет
	}

	for {
		fmt.Println("\n--- МЕНЮ КЛИЕНТА ---")
		fmt.Println("1. Регистрация")
		fmt.Println("2. Вход (Логин)")
		fmt.Println("3. Получить список элементов (Read)")
		fmt.Println("4. Создать элемент (Create)")
		fmt.Println("5. Обновить элемент (Update)")
		fmt.Println("6. Удалить элемент (Delete)")
		fmt.Println("0. Выход")

		choice := readInput("Выберите действие: ")

		switch choice {
		case "1":
			register()
		case "2":
			login()
		case "3":
			getItems()
		case "4":
			createItem()
		case "5":
			updateItem()
		case "6":
			deleteItem()
		case "0":
			fmt.Println("Выход...")
			return
		default:
			fmt.Println("Неверный выбор.")
		}
	}
}

func register() {
	username := readInput("Введите логин: ")
	password := readInput("Введите пароль: ")

	body := map[string]string{"username": username, "password": password}
	jsonBody, _ := json.Marshal(body)

	resp, err := http.Post("http://localhost:8080/register", "application/json", bytes.NewBuffer(jsonBody))
	if err != nil {
		fmt.Println("Ошибка сети:", err)
		return
	}
	defer resp.Body.Close()
	printResponse(resp)
}

func login() {
	username := readInput("Введите логин: ")
	password := readInput("Введите пароль: ")

	body := map[string]string{"username": username, "password": password}
	jsonBody, _ := json.Marshal(body)

	resp, err := http.Post("http://localhost:8080/login", "application/json", bytes.NewBuffer(jsonBody))
	if err != nil {
		fmt.Println("Ошибка сети:", err)
		return
	}
	defer resp.Body.Close()

	// Если успешно - сохраняем токен
	if resp.StatusCode == http.StatusOK {
		var res map[string]string
		json.NewDecoder(resp.Body).Decode(&res)
		authToken = res["token"]
		fmt.Println("Успешный вход! Токен сохранен.")
	} else {
		printResponse(resp)
	}
}

func getItems() {
	if authToken == "" {
		fmt.Println("Сначала авторизуйтесь!")
		return
	}

	req, _ := http.NewRequest("GET", "http://localhost:8080/items", nil)
	req.Header.Set("Authorization", "Bearer "+authToken) // Передача токена (п.4)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Ошибка сети:", err)
		return
	}
	defer resp.Body.Close()
	printResponse(resp)
}

func createItem() {
	if authToken == "" {
		fmt.Println("Сначала авторизуйтесь!")
		return
	}

	name := readInput("Введите название элемента: ")
	owner := readInput("Введите владельца: ")

	body := map[string]string{"name": name, "owner": owner}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "http://localhost:8080/items/create", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+authToken) // Передача токена

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Ошибка сети:", err)
		return
	}
	defer resp.Body.Close()
	printResponse(resp)
}

func updateItem() {
	if authToken == "" {
		fmt.Println("Сначала авторизуйтесь!")
		return
	}

	id := readInput("Введите ID элемента для обновления: ")
	name := readInput("Введите новое название: ")
	owner := readInput("Введите нового владельца: ")

	body := map[string]string{"name": name, "owner": owner}
	jsonBody, _ := json.Marshal(body)

	url := fmt.Sprintf("http://localhost:8080/items/%s", id)
	req, _ := http.NewRequest("PUT", url, bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+authToken)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Ошибка сети:", err)
		return
	}
	defer resp.Body.Close()
	printResponse(resp)
}

func deleteItem() {
	if authToken == "" {
		fmt.Println("Сначала авторизуйтесь!")
		return
	}

	id := readInput("Введите ID элемента для удаления: ")
	url := fmt.Sprintf("http://localhost:8080/items/%s", id)

	req, _ := http.NewRequest("DELETE", url, nil)
	req.Header.Set("Authorization", "Bearer "+authToken)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Ошибка сети:", err)
		return
	}
	defer resp.Body.Close()
	printResponse(resp)
}

// Красивый вывод ответа от сервера
func printResponse(resp *http.Response) {
	bodyBytes, _ := io.ReadAll(resp.Body)

	var prettyJSON bytes.Buffer
	if err := json.Indent(&prettyJSON, bodyBytes, "", "  "); err == nil {
		fmt.Printf("[Статус: %d]\n%s\n", resp.StatusCode, prettyJSON.String())
	} else {
		fmt.Printf("[Статус: %d]\n%s\n", resp.StatusCode, string(bodyBytes))
	}
}
