package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Модель пользователя (как на сервере)
type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

const serverURL = "http://localhost:8080/users"
const loginURL = "http://localhost:8080/login"

// Глобальная переменная для хранения токена сессии
var authToken string

// ПУНКТ 4: АВТОРИЗАЦИЯ ПОЛЬЗОВАТЕЛЯ
func login() {
	fmt.Println("Авторизация...")
	resp, err := http.Get(loginURL)
	if err != nil {
		fmt.Println("Ошибка сети: сервер не запущен?")
		return
	}
	defer resp.Body.Close()

	// Читаем токен из ответа сервера
	var result map[string]string
	json.NewDecoder(resp.Body).Decode(&result)
	authToken = result["token"]
	fmt.Println("Успешный вход! Токен сохранен.")
}

// Вспомогательная функция для отправки запросов с токеном
func makeRequest(method, url string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, err
	}

	// Передаем токен в заголовке (Пункт 4)
	if authToken != "" {
		req.Header.Set("Authorization", "Bearer "+authToken)
	}
	// Указываем формат JSON для POST и PUT
	if method == http.MethodPost || method == http.MethodPut {
		req.Header.Set("Content-Type", "application/json")
	}

	client := &http.Client{}
	return client.Do(req)
}

// ПУНКТ 1 и 2: CRUD ОПЕРАЦИИ И ОБРАБОТКА ОТВЕТОВ

// GET: Получить всех (с форматированным выводом)
func getUsers() {
	resp, err := makeRequest(http.MethodGet, serverURL, nil)
	if err != nil {
		fmt.Println("Ошибка сети")
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var users []User
	json.Unmarshal(body, &users)

	fmt.Println("\n--- Список пользователей ---")
	for _, u := range users {
		fmt.Printf("ID: %d | Имя: %s | Возраст: %d\n", u.ID, u.Name, u.Age)
	}
	fmt.Println("----------------------------")
}

// POST: Добавить
func createUser() {
	var name string
	var age int
	fmt.Print("Введите имя: ")
	fmt.Scan(&name)
	fmt.Print("Введите возраст: ")
	fmt.Scan(&age)

	newUser := User{Name: name, Age: age}
	jsonData, _ := json.Marshal(newUser)

	resp, err := makeRequest(http.MethodPost, serverURL, bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Println("Ошибка сети")
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusCreated {
		fmt.Println("Пользователь успешно добавлен!")
	} else {
		fmt.Println("Ошибка добавления (проверьте возраст от 0 до 150)")
	}
}

// PUT: Обновить
func updateUser() {
	var id, age int
	var name string
	fmt.Print("Введите ID пользователя для обновления: ")
	fmt.Scan(&id)
	fmt.Print("Введите новое имя: ")
	fmt.Scan(&name)
	fmt.Print("Введите новый возраст: ")
	fmt.Scan(&age)

	updatedUser := User{Name: name, Age: age}
	jsonData, _ := json.Marshal(updatedUser)

	url := fmt.Sprintf("%s/%d", serverURL, id)
	resp, err := makeRequest(http.MethodPut, url, bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Println("Ошибка сети")
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		fmt.Println("Пользователь обновлен!")
	} else {
		fmt.Println("Пользователь не найден")
	}
}

// DELETE: Удалить
func deleteUser() {
	var id int
	fmt.Print("Введите ID пользователя для удаления: ")
	fmt.Scan(&id)

	url := fmt.Sprintf("%s/%d", serverURL, id)
	resp, err := makeRequest(http.MethodDelete, url, nil)
	if err != nil {
		fmt.Println("Ошибка сети")
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNoContent || resp.StatusCode == http.StatusOK {
		fmt.Println("Пользователь удален!")
	} else {
		fmt.Println("Пользователь не найден")
	}
}

// ПУНКТ 3: ИНТЕРФЕЙС ПОЛЬЗОВАТЕЛЯ (МЕНЮ)
func main() {
	// Сначала авторизуемся
	login()

	for {
		fmt.Println("\n=== МЕНЮ УПРАВЛЕНИЯ ===")
		fmt.Println("1. Показать всех пользователей")
		fmt.Println("2. Добавить пользователя")
		fmt.Println("3. Обновить пользователя")
		fmt.Println("4. Удалить пользователя")
		fmt.Println("0. Выход")
		fmt.Print("Выберите действие: ")

		var choice string
		fmt.Scan(&choice)

		switch choice {
		case "1":
			getUsers()
		case "2":
			createUser()
		case "3":
			updateUser()
		case "4":
			deleteUser()
		case "0":
			fmt.Println("Выход...")
			return
		default:
			fmt.Println("Неверный ввод")
		}
	}
}
