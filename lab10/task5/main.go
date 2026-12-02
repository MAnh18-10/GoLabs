package main

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var secretKey = []byte("super_secret_key")

func main() {
	// 1. Генерация токена (Сервер)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": 1,
		"role":    "admin",
		"exp":     time.Now().Add(time.Hour * 1).Unix(),
	})

	tokenString, _ := token.SignedString(secretKey)
	fmt.Println("Сгенерированный токен:")
	fmt.Println(tokenString)
	fmt.Println("--------------------------------------------------")

	// 2. Проверка токена (Сервер)
	parsedToken, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		return secretKey, nil
	})

	if err != nil {
		fmt.Println("Доступ запрещен! Токен невалиден или истек.")
		return
	}

	if claims, ok := parsedToken.Claims.(jwt.MapClaims); ok && parsedToken.Valid {
		fmt.Println("Доступ разрешен! Токен валиден.")
		fmt.Println("Данные пользователя:", claims["user_id"], claims["role"])
	}
}
