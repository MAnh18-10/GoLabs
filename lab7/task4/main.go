package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// hello — обработчик GET-запроса. Просто возвращает текст в браузер.
func hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Привет! Это GET-запрос.")
}

// data — обработчик POST-запроса. Читает JSON и выводит его в консоль.
func data(w http.ResponseWriter, r *http.Request) {
	// Создаем словарь для хранения входящих данных
	var obj map[string]interface{}

	// Читаем тело запроса (r.Body) и превращаем JSON в объект Go
	json.NewDecoder(r.Body).Decode(&obj)
	fmt.Println("Получен JSON:", obj)

	// Отправляем статус 200 (OK) и текстовый ответ клиенту
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "Данные приняты")
}

func main() {
	// Связываем URL-адреса с функциями-обработчиками
	http.HandleFunc("/hello", hello)
	http.HandleFunc("/data", data)

	// Выводим подсказку и запускаем сервер на 8081 порту
	fmt.Println("HTTP сервер на :8081")
	http.ListenAndServe(":8081", nil)
}

// Для проверки в браузере: http://localhost:8081/hello
