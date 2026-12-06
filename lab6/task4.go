package main

import (
	"fmt"
	"sync"
)

// демонстрация гонки данных и её устранения через sync.Mutex.
func Task4() {
	const (
		goroutines = 10
		increments = 1000000
	)

	// 1. БЕЗ мьютекса (гонка данных)
	var counterNoMu int
	var wg sync.WaitGroup

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < increments; j++ {
				counterNoMu++ // ← data race
			}
		}()
	}
	wg.Wait()
	fmt.Printf("Без мьютекса: %d (ожидалось %d)\n", counterNoMu, goroutines*increments)

	// 2. С мьютексом
	var (
		mu      sync.Mutex
		counter int
	)
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < increments; j++ {
				mu.Lock()
				counter++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	fmt.Printf("С мьютексом:  %d (ожидалось %d)\n", counter, goroutines*increments)
}
