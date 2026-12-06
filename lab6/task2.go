package main

import "fmt"

// отправляет первые n чисел Фибоначчи в канал и закрывает его.
func fibonacciGenerator(n int, ch chan<- int) {
	a, b := 0, 1
	for i := 0; i < n; i++ {
		ch <- a
		a, b = b, a+b
	}
	close(ch) // ← сигнал «данных больше не будет»
}

// генератор в одной горутине, приёмник в main.
func Task2() {
	ch := make(chan int) // небуферизованный

	go fibonacciGenerator(10, ch)

	fmt.Print("Первые 10 чисел Фибоначчи: ")
	for v := range ch { // range по каналу завершится сам после close
		fmt.Print(v, " ")
	}
	fmt.Println()
}
