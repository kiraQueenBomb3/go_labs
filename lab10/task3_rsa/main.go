package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
)

// Генерация ключей и сохранение в файлы
func generateKeys() (*rsa.PrivateKey, *rsa.PublicKey) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}
	publicKey := &privateKey.PublicKey

	// Сохраняем приватный ключ
	privBytes := x509.MarshalPKCS1PrivateKey(privateKey)
	privPem := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: privBytes})
	os.WriteFile("private.pem", privPem, 0600)

	// Сохраняем публичный ключ
	pubBytes, _ := x509.MarshalPKIXPublicKey(publicKey)
	pubPem := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubBytes})
	os.WriteFile("public.pem", pubPem, 0644)

	return privateKey, publicKey
}

// Подпись сообщения
func signMessage(privateKey *rsa.PrivateKey, message string) []byte {
	hashed := sha256.Sum256([]byte(message))
	signature, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, hashed[:])
	if err != nil {
		panic(err)
	}
	return signature
}

// Проверка подписи
func verifySignature(publicKey *rsa.PublicKey, message string, signature []byte) bool {
	hashed := sha256.Sum256([]byte(message))
	err := rsa.VerifyPKCS1v15(publicKey, crypto.SHA256, hashed[:], signature)
	return err == nil
}

func main() {
	fmt.Println("--- RSA ЦИФРОВАЯ ПОДПИСЬ ---")
	fmt.Println("Генерация ключей... (сохранены в private.pem и public.pem)")
	privKey, pubKey := generateKeys()

	fmt.Print("\nВведите сообщение для подписи (Сторона А): ")
	var message string
	fmt.Scan(&message)

	// Сторона А подписывает
	signature := signMessage(privKey, message)
	fmt.Printf("✍️  Сообщение подписано. Размер подписи: %d байт\n", len(signature))

	fmt.Println("\n--- ПЕРЕДАЧА СООБЩЕНИЯ ПО СЕТИ ---")
	fmt.Printf("Сообщение: %s\n", message)
	fmt.Printf("Подпись: %x... (сокращено)\n", signature[:10])

	// Сторона Б проверяет
	fmt.Println("\n--- ПРОВЕРКА (Сторона Б) ---")

	// Проверяем оригинал
	if verifySignature(pubKey, message, signature) {
		fmt.Println("✅ Подпись ВЕРНА. Сообщение не изменено.")
	} else {
		fmt.Println("❌ Подпись НЕВЕРНА!")
	}

	// Проверяем подделанное сообщение (демонстрация)
	fakeMessage := message + " (взлом)"
	fmt.Printf("\nПробуем проверить подделанное сообщение: \"%s\"\n", fakeMessage)
	if verifySignature(pubKey, fakeMessage, signature) {
		fmt.Println("✅ Подпись ВЕРНА. (Такого быть не должно!)")
	} else {
		fmt.Println("❌ Подпись НЕВЕРНА! Подделка обнаружена.")
	}
}
