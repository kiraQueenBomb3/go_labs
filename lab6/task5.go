package main

import (
	"fmt"
	"sync"
)

// запрос на вычисление.
type Request struct {
	A, B  float64
	Op    string       // "+", "-", "*", "/"
	Reply chan float64 // канал, куда сервер положит ответ
}

// серверная часть: обрабатывает запросы, пока requests не закрыт.
func calculatorServer(requests <-chan Request, done chan<- struct{}) {
	for req := range requests {
		var result float64
		switch req.Op {
		case "+":
			result = req.A + req.B
		case "-":
			result = req.A - req.B
		case "*":
			result = req.A * req.B
		case "/":
			if req.B == 0 {
				fmt.Println("  [server] деление на ноль, возвращаю 0")
				result = 0
			} else {
				result = req.A / req.B
			}
		default:
			fmt.Printf("  [server] неизвестная операция %q\n", req.Op)
			result = 0
		}
		req.Reply <- result
	}
	close(done) // сообщаем, что сервер завершился
}

// многопоточный калькулятор.
func Task5() {
	requests := make(chan Request, 10)
	done := make(chan struct{})

	go calculatorServer(requests, done)

	// клиенты
	type job struct {
		a, b float64
		op   string
	}
	jobs := []job{
		{10, 5, "+"},
		{10, 5, "-"},
		{10, 5, "*"},
		{10, 5, "/"},
		{7, 0, "/"},
		{2, 3, "^"},
	}

	var wg sync.WaitGroup
	for _, j := range jobs {
		wg.Add(1)
		go func(a, b float64, op string) {
			defer wg.Done()
			reply := make(chan float64)
			requests <- Request{A: a, B: b, Op: op, Reply: reply}
			result := <-reply
			fmt.Printf("  [client] %.1f %s %.1f = %.2f\n", a, op, b, result)
		}(j.a, j.b, j.op)
	}

	wg.Wait()
	close(requests) // сервер увидит закрытие и завершится
	<-done          // дождёмся, пока сервер реально закроется
}
