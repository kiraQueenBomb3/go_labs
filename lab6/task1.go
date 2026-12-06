package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// вычисляет факториал (долгая операция для демонстрации).
func factorialFact(n int) int {
	result := 1
	for i := 2; i <= n; i++ {
		time.Sleep(20 * time.Millisecond) // имитация задержки
		result *= i
	}
	return result
}

// генерирует 5 случайных чисел с задержкой.
func randomNumbers() []int {
	nums := make([]int, 5)
	for i := range nums {
		time.Sleep(30 * time.Millisecond)
		nums[i] = rand.Intn(100)
	}
	return nums
}

// считает сумму 1 + 1/2 + 1/3 + ... + 1/n.
func seriesSum(n int) float64 {
	sum := 0.0
	for i := 1; i <= n; i++ {
		time.Sleep(15 * time.Millisecond)
		sum += 1.0 / float64(i)
	}
	return sum
}

// запускает три функции параллельно и ждёт завершения всех.
func Task1() {
	start := time.Now()
	var wg sync.WaitGroup

	wg.Add(3)

	go func() {
		defer wg.Done()
		fmt.Printf("[factorial] 10! = %d\n", factorialFact(10))
	}()

	go func() {
		defer wg.Done()
		fmt.Printf("[random]    5 случайных чисел: %v\n", randomNumbers())
	}()

	go func() {
		defer wg.Done()
		fmt.Printf("[series]    сумма 1/i для i=1..20 = %.4f\n", seriesSum(20))
	}()

	wg.Wait()
	fmt.Printf("Все три горутины завершились за %v\n", time.Since(start))
}
