package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
)

// Хранилище сессий (в реальности тут должна быть база данных)
var sessions = make(map[string]string) // session_id -> csrf_token

func main() {
	http.HandleFunc("/login", loginHandler)
	http.HandleFunc("/transfer", transferHandler) // Защищенный маршрут

	fmt.Println("Сервер с защитой от CSRF запущен на :8080")
	http.ListenAndServe(":8080", nil)
}

// 1. Логин: создаем сессию и выдаем CSRF-токен
func loginHandler(w http.ResponseWriter, r *http.Request) {
	// Генерируем случайный ID сессии
	sessionID := generateRandomString(16)
	// Генерируем случайный CSRF-токен
	csrfToken := generateRandomString(16)

	// Сохраняем их в память (связка сессия -> токен)
	sessions[sessionID] = csrfToken

	// Отдаем ID сессии браузеру в Cookie
	http.SetCookie(w, &http.Cookie{
		Name:  "session_id",
		Value: sessionID,
		Path:  "/",
	})

	// Отдаем CSRF-токен (в реальности он передается на страницу в HTML)
	fmt.Fprintf(w, "Вы вошли! Ваш CSRF-токен: %s\n", csrfToken)
}

// 2. Защищенный маршрут: проверяем сессию и CSRF-токен
func transferHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Только POST", http.StatusMethodNotAllowed)
		return
	}

	// Достаем Cookie (ID сессии)
	cookie, err := r.Cookie("session_id")
	if err != nil {
		http.Error(w, "Нет сессии. Авторизуйтесь!", http.StatusUnauthorized)
		return
	}

	// Проверяем, существует ли такая сессия
	sessionToken, exists := sessions[cookie.Value]
	if !exists {
		http.Error(w, "Сессия не найдена", http.StatusUnauthorized)
		return
	}

	// Достаем CSRF-токен из заголовка запроса (его должен прислать клиент)
	clientCSRFToken := r.Header.Get("X-CSRF-Token")

	// Сравниваем токен из сессии с тем, что прислал клиент
	if clientCSRFToken != sessionToken {
		http.Error(w, "Ошибка CSRF: неверный токен!", http.StatusForbidden)
		return
	}

	// Если всё совпало — выполняем действие
	fmt.Fprintln(w, "Успешно! Перевод выполнен (имитация).")
}

// Вспомогательная функция для генерации случайных строк
func generateRandomString(length int) string {
	b := make([]byte, length)
	rand.Read(b)
	return hex.EncodeToString(b)
}
