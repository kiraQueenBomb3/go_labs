package main

import (
	"crypto/md5"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
)

// Функция для вычисления хэша в зависимости от выбранного алгоритма
func getHash(algorithm, text string) string {
	var hashBytes []byte
	switch algorithm {
	case "MD5":
		h := md5.Sum([]byte(text))
		hashBytes = h[:]
	case "SHA-256":
		h := sha256.Sum256([]byte(text))
		hashBytes = h[:]
	case "SHA-512":
		h := sha512.Sum512([]byte(text))
		hashBytes = h[:]
	default:
		return ""
	}
	return hex.EncodeToString(hashBytes)
}

func main() {
	for {
		fmt.Println("\n--- УТИЛИТА ХЭШИРОВАНИЯ ---")
		fmt.Println("1. Вычислить хэш строки")
		fmt.Println("2. Проверить целостность (сверить хэш)")
		fmt.Println("0. Выход")
		fmt.Print("Выбор: ")

		var choice int
		fmt.Scan(&choice)

		if choice == 0 {
			break
		}

		if choice == 1 {
			var text, alg string
			fmt.Print("Введите строку: ")
			fmt.Scan(&text)
			fmt.Print("Выберите алгоритм (MD5, SHA-256, SHA-512): ")
			fmt.Scan(&alg)

			hash := getHash(alg, text)
			if hash == "" {
				fmt.Println("Неизвестный алгоритм!")
			} else {
				fmt.Printf("Хэш (%s): %s\n", alg, hash)
			}
		} else if choice == 2 {
			var text, alg, expectedHash string
			fmt.Print("Введите строку: ")
			fmt.Scan(&text)
			fmt.Print("Выберите алгоритм (MD5, SHA-256, SHA-512): ")
			fmt.Scan(&alg)
			fmt.Print("Введите ожидаемый хэш для сверки: ")
			fmt.Scan(&expectedHash)

			actualHash := getHash(alg, text)
			if actualHash == expectedHash {
				fmt.Println("✅ Целостность подтверждена! Хэши совпадают.")
			} else {
				fmt.Println("❌ ОШИБКА! Хэши не совпадают. Данные повреждены или изменены.")
			}
		}
	}
}
