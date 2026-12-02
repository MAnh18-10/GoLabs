package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
)

func main() {
	key := []byte("this_is_a_32_byte_secret_key_123") // Ключ 32 байта
	text := []byte("Привет! Это секретные данные.")

	// 1. ШИФРОВАНИЕ
	block, _ := aes.NewCipher(key)
	gcm, _ := cipher.NewGCM(block)
	nonce := make([]byte, gcm.NonceSize())
	io.ReadFull(rand.Reader, nonce)

	ciphertext := gcm.Seal(nonce, nonce, text, nil)
	fmt.Println("Зашифровано (HEX):", hex.EncodeToString(ciphertext))

	// 2. РАСШИФРОВАНИЕ
	nonceSize := gcm.NonceSize()
	nonceDec, ciphertextDec := ciphertext[:nonceSize], ciphertext[nonceSize:]

	plaintext, _ := gcm.Open(nil, nonceDec, ciphertextDec, nil)
	fmt.Println("Расшифровано:", string(plaintext))
}
