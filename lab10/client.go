package main

import (
	"bufio"
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"os"
	"strings"
)

var (
	authToken string
	csrfToken string
	client    *http.Client
)

func readInput(prompt string) string {
	fmt.Print(prompt)
	reader := bufio.NewReader(os.Stdin)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}

func initClient() {
	caCert, err := os.ReadFile("server.crt")
	if err != nil {
		fmt.Println("Ошибка: нет файла server.crt")
		os.Exit(1)
	}
	caCertPool := x509.NewCertPool()
	caCertPool.AppendCertsFromPEM(caCert)

	clientCert, _ := tls.LoadX509KeyPair("server.crt", "server.key")

	tlsConfig := &tls.Config{
		RootCAs:      caCertPool,
		Certificates: []tls.Certificate{clientCert},
	}

	jar, _ := cookiejar.New(nil)

	client = &http.Client{
		Transport: &http.Transport{TLSClientConfig: tlsConfig},
		Jar:       jar,
	}
}

func login() {
	username := readInput("Логин: ")
	password := readInput("Пароль: ")

	body := map[string]string{"username": username, "password": password}
	jsonBody, _ := json.Marshal(body)

	resp, err := client.Post("https://localhost:8443/login", "application/json", bytes.NewBuffer(jsonBody))
	if err != nil {
		fmt.Println("Ошибка сети:", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		var res map[string]string
		json.NewDecoder(resp.Body).Decode(&res)
		authToken = res["token"]
		csrfToken = res["csrf"]
		fmt.Printf("✅ Успешный вход! Роль: %s\n", res["role"])
	} else {
		printResponse(resp)
	}
}

func getItems() {
	req, _ := http.NewRequest("GET", "https://localhost:8443/items", nil)
	req.Header.Set("Authorization", "Bearer "+authToken)
	resp, _ := client.Do(req)
	printResponse(resp)
}

func createItem() {
	name := readInput("Название: ")
	owner := readInput("Владелец: ")
	body := map[string]string{"name": name, "owner": owner}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "https://localhost:8443/items/create", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+authToken)
	req.Header.Set("X-CSRF-Token", csrfToken)

	resp, _ := client.Do(req)
	printResponse(resp)
}

func updateItem() {
	id := readInput("ID элемента для обновления: ")
	name := readInput("Новое название: ")
	owner := readInput("Новый владелец: ")

	body := map[string]string{"name": name, "owner": owner}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("PUT", "https://localhost:8443/items/"+id, bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+authToken)
	req.Header.Set("X-CSRF-Token", csrfToken) // Передаем CSRF

	resp, _ := client.Do(req)
	printResponse(resp)
}

func deleteItem() {
	id := readInput("ID для удаления: ")
	req, _ := http.NewRequest("DELETE", "https://localhost:8443/items/"+id, nil)
	req.Header.Set("Authorization", "Bearer "+authToken)
	req.Header.Set("X-CSRF-Token", csrfToken)

	resp, _ := client.Do(req)
	printResponse(resp)
}

func printResponse(resp *http.Response) {
	if resp == nil {
		return
	}
	defer resp.Body.Close()
	bodyBytes, _ := io.ReadAll(resp.Body)
	var prettyJSON bytes.Buffer
	if err := json.Indent(&prettyJSON, bodyBytes, "", "  "); err == nil {
		fmt.Printf("[Статус: %d]\n%s\n", resp.StatusCode, prettyJSON.String())
	} else {
		fmt.Printf("[Статус: %d]\n%s\n", resp.StatusCode, string(bodyBytes))
	}
}

func main() {
	initClient()
	for {
		fmt.Println("\n--- БЕЗОПАСНЫЙ КЛИЕНТ ---")
		fmt.Println("1. Вход (Логин)")
		fmt.Println("2. Получить элементы (Read)")
		fmt.Println("3. Создать элемент (Create)")
		fmt.Println("4. Обновить элемент (Update - только admin)")
		fmt.Println("5. Удалить элемент (Delete - только admin)")
		fmt.Println("0. Выход")

		switch readInput("Выбор: ") {
		case "1":
			login()
		case "2":
			getItems()
		case "3":
			createItem()
		case "4":
			updateItem()
		case "5":
			deleteItem()
		case "0":
			return
		}
	}
}
