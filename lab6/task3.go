package main

import (
	"fmt"
	"math/rand"
	"time"
)

// выдаёт случайные числа в канал, пока не остановят.
func randomProducer(numbers chan<- int, stop <-chan struct{}) {
	for {
		select {
		case numbers <- rand.Intn(100):
			time.Sleep(50 * time.Millisecond)
		case <-stop:
			close(numbers)
			return
		}
	}
}

// читает числа из in и отправляет текст о чётности в out.
func parityProducer(in <-chan int, out chan<- string, stop <-chan struct{}) {
	for {
		select {
		case n, ok := <-in:
			if !ok {
				close(out)
				return
			}
			if n%2 == 0 {
				out <- fmt.Sprintf("%d — чётное", n)
			} else {
				out <- fmt.Sprintf("%d — нечётное", n)
			}
		case <-stop:
			close(out)
			return
		}
	}
}

// select принимает из двух каналов: чисел и сообщений о чётности.
func Task3() {
	numbers := make(chan int)
	messages := make(chan string)
	stop := make(chan struct{})

	go randomProducer(numbers, stop)
	go parityProducer(numbers, messages, stop)

	// Принимаем 10 сообщений из обоих каналов через select
	got := 0
	for got < 10 {
		select {
		case n := <-numbers:
			fmt.Printf("[raw]     %d\n", n)
		case msg := <-messages:
			fmt.Printf("[parity]  %s\n", msg)
			got++
		}
	}

	close(stop)                       // останавливаем продюсеров
	time.Sleep(50 * time.Millisecond) // даём им корректно завершиться
	fmt.Println("select завершил приём 10 сообщений")
}
