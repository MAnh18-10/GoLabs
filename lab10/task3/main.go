package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"fmt"
)

func main() {
	// 1. Генерируем пару ключей
	privateKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	publicKey := &privateKey.PublicKey

	message := []byte("Я подтверждаю сделку")
	hash := sha256.Sum256(message)

	// 2. Подписываем закрытым ключом
	signature, _ := rsa.SignPKCS1v15(rand.Reader, privateKey, 0, hash[:])
	fmt.Printf("Подпись создана (первые 20 байт): %x...\n", signature[:20])

	// 3. Проверяем открытым ключом
	err := rsa.VerifyPKCS1v15(publicKey, 0, hash[:], signature)
	if err != nil {
		fmt.Println("Подпись НЕВЕРНА! Сообщение изменено.")
	} else {
		fmt.Println("Подпись ВЕРНА! Сообщение подлинное.")
	}
}
