// task 2, client
package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"time"
)

const addr = "localhost:8080"

func main() {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		log.Fatalf("не удалось подключиться к %s: %v", addr, err)
	}
	defer conn.Close()

	fmt.Printf("подключены к %s\n", addr)
	fmt.Println("вводите сообщения, пустая строка — выход")

	// читаем ответы сервера в отдельной горутине
	go func() {
		scanner := bufio.NewScanner(conn)
		for scanner.Scan() {
			fmt.Println("  ← сервер:", scanner.Text())
		}
	}()

	// читаем с клавиатуры и шлём на сервер
	stdin := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("> ")
		if !stdin.Scan() {
			return
		}
		msg := strings.TrimSpace(stdin.Text())
		if msg == "" {
			break
		}
		if _, err := conn.Write([]byte(msg + "\n")); err != nil {
			log.Printf("Write: %v", err)
			return
		}
		time.Sleep(100 * time.Millisecond) // даём серверу ответить раньше, чем выведем следующий ">"
	}

	// закрываем соединение
	conn.Close()
	fmt.Println("отключились")
}
