// task 3, server with many clients at the same time
package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

const addr = ":8080"

func main() {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("не удалось занять порт %s: %v", addr, err)
	}

	// контекст, который отменится по Ctrl+C или SIGTERM
	ctx, stop := signal.NotifyContext(context.Background(),
		os.Interrupt, syscall.SIGTERM)
	defer stop()

	var wg sync.WaitGroup

	// отдельная горутина: ждёт сигнал и закрывает listener,
	// чтобы Accept() вернул ошибку и главный цикл завершился
	go func() {
		<-ctx.Done()
		log.Println("получен сигнал остановки, закрываю listener...")
		listener.Close()
	}()

	log.Printf("многопоточный TCP-сервер слушает %s", addr)
	fmt.Println("Ctrl+C для корректной остановки")

	for {
		conn, err := listener.Accept()
		if err != nil {
			// если listener закрыт из-за shutdown — это не ошибка
			if ctx.Err() != nil {
				break
			}
			log.Printf("Accept: %v", err)
			continue
		}

		wg.Add(1)
		go func(c net.Conn) {
			defer wg.Done()
			handleConn(ctx, c)
		}(conn)
	}

	// ждём, пока все активные соединения завершатся
	log.Println("жду завершения активных соединений...")
	wg.Wait()
	log.Println("сервер остановлен")
}

// handleConn обслуживает одно соединение, пока клиент не отключится
// или пока не отменят ctx.
func handleConn(ctx context.Context, conn net.Conn) {
	defer conn.Close()

	remote := conn.RemoteAddr().String()
	log.Printf("[+] клиент подключился: %s", remote)
	defer log.Printf("[-] клиент отключился: %s", remote)

	// при отмене ctx принудительно закрываем соединение,
	// чтобы разблокировать scanner.Scan()
	go func() {
		<-ctx.Done()
		conn.Close()
	}()

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		msg := scanner.Text()
		log.Printf("[%s] %q", remote, msg)

		reply := fmt.Sprintf("OK: получено %q в %s\n",
			msg, time.Now().Format("15:04:05"))
		if _, err := conn.Write([]byte(reply)); err != nil {
			return
		}
	}
}
