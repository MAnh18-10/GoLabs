package main

import (
	"crypto/md5"
	"crypto/sha256"
	"crypto/sha512"
	"fmt"
)

func main() {
	text := "Секретное сообщение"

	// 1. Вычисляем разные хеши
	fmt.Printf("MD5:     %x\n", md5.Sum([]byte(text)))
	fmt.Printf("SHA-256: %x\n", sha256.Sum256([]byte(text)))
	fmt.Printf("SHA-512: %x\n", sha512.Sum512([]byte(text)))

	// 2. Проверка целостности (сравнение хешей)
	savedHash := fmt.Sprintf("%x", sha256.Sum256([]byte("пароль123")))
	userInput := "пароль123"
	currentHash := fmt.Sprintf("%x", sha256.Sum256([]byte(userInput)))

	if savedHash == currentHash {
		fmt.Println("Проверка целостности: ПАРОЛЬ ВЕРНЫЙ")
	} else {
		fmt.Println("Проверка целостности: ПАРОЛЬ НЕВЕРНЫЙ")
	}
}
