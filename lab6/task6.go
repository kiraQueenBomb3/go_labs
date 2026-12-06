package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
)

// переворачивает строку по рунам.
func reverseString(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// читает задачи из jobs, реверсирует, кладёт в results.
func worker(id int, jobs <-chan string, results chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	for s := range jobs {
		results <- fmt.Sprintf("[worker %d] %q → %q", id, s, reverseString(s))
	}
}

// пул воркеров, N задаёт пользователь.
func Task6() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Сколько воркеров запустить? ")
	scanner.Scan()
	n, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
	if err != nil || n < 1 {
		fmt.Println("Некорректное число, ставлю 3")
		n = 3
	}

	data := []string{
		"привет", "мир", "golang", "горутина",
		"канал", "мьютекс", "пул воркеров", "селект",
		"строки", "разворот",
	}

	jobs := make(chan string, len(data))
	results := make(chan string, len(data))

	var wg sync.WaitGroup
	for i := 1; i <= n; i++ {
		wg.Add(1)
		go worker(i, jobs, results, &wg)
	}

	// кормим задачи
	go func() {
		for _, s := range data {
			jobs <- s
		}
		close(jobs)
	}()

	// закрываем results, когда все воркеры закончили
	go func() {
		wg.Wait()
		close(results)
	}()

	fmt.Printf("Запущено %d воркеров, задач %d:\n", n, len(data))
	for r := range results {
		fmt.Println(r)
	}
}
