package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
)

// Создает 32-байтовый ключ из любого пароля
func getKey(password string) []byte {
	hash := sha256.Sum256([]byte(password))
	return hash[:]
}

// Шифрование
func encrypt(plaintext, password string) (string, error) {
	key := getKey(password)
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	// Генерируем случайный вектор инициализации (nonce)
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	// Шифруем и присоединяем nonce в начало
	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// Расшифровка
func decrypt(cryptoText, password string) (string, error) {
	key := getKey(password)
	data, err := base64.StdEncoding.DecodeString(cryptoText)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", fmt.Errorf("неверный формат данных")
	}

	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("неверный ключ или данные повреждены")
	}

	return string(plaintext), nil
}

func main() {
	fmt.Println("--- AES ШИФРОВАНИЕ ---")

	fmt.Print("Введите строку для шифрования: ")
	var text string
	fmt.Scan(&text)

	fmt.Print("Введите секретный ключ (пароль): ")
	var password string
	fmt.Scan(&password)

	encrypted, err := encrypt(text, password)
	if err != nil {
		fmt.Println("Ошибка шифрования:", err)
		return
	}
	fmt.Println("\n🔒 Зашифрованный текст (Base64):")
	fmt.Println(encrypted)

	fmt.Println("\n--- РАСШИФРОВКА ---")
	fmt.Print("Введите ключ для расшифровки: ")
	var decryptPassword string
	fmt.Scan(&decryptPassword)

	decrypted, err := decrypt(encrypted, decryptPassword)
	if err != nil {
		fmt.Println("❌ Ошибка:", err)
	} else {
		fmt.Println("🔓 Расшифрованный текст:", decrypted)
	}
}
