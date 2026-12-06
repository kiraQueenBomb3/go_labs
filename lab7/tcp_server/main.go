// task 1, sever, one listener at the same time
package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"time"
)

const addr = ":8080"

func main() {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("не удалось занять порт %s: %v", addr, err)
	}
	defer listener.Close()

	log.Printf("TCP-сервер слушает %s", addr)
	fmt.Println("Ctrl+C для остановки")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Accept: %v", err)
			return
		}
		handleConn(conn)
	}
}

// обслуживает одно соединение: читает строки, отвечает подтверждением.
func handleConn(conn net.Conn) {
	defer conn.Close()

	remote := conn.RemoteAddr().String()
	log.Printf("подключился клиент %s", remote)

	// читаем построчно
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		msg := scanner.Text()
		log.Printf("[%s] %q", remote, msg)

		// ответ клиенту с подтверждением и временем
		reply := fmt.Sprintf("OK: получено %q в %s\n",
			msg, time.Now().Format("15:04:05"))
		if _, err := conn.Write([]byte(reply)); err != nil {
			log.Printf("Write: %v", err)
			return
		}
	}
	if err := scanner.Err(); err != nil {
		log.Printf("[%s] чтение: %v", remote, err)
	}
	log.Printf("клиент %s отключился", remote)
}
