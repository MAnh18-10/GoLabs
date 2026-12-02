package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	_ "modernc.org/sqlite"
)

// Модель пользователя
type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

var db *sql.DB

func main() {
	var err error

	// ЗАДАНИЕ 2: Подключение БД
	db, err = sql.Open("sqlite", "database.db")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	// Создание таблицы
	createTableSQL := `CREATE TABLE IF NOT EXISTS users (
		"id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
		"name" TEXT NOT NULL,
		"age" INTEGER NOT NULL
	);`
	_, err = db.Exec(createTableSQL)
	if err != nil {
		panic(err)
	}

	// Добавление тестовых данных
	var count int
	db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if count == 0 {
		db.Exec("INSERT INTO users (name, age) VALUES ('Диана', 18), ('Иван', 20)")
	}

	// ЗАДАНИЕ 1: Маршруты REST API
	http.HandleFunc("/users", handleUsers)
	http.HandleFunc("/users/", handleUserByID)

	// Маршрут для авторизации (для 9-й лабы)
	http.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `{"token": "secret-token-123"}`)
	})

	fmt.Println("REST API с базой данных SQLite запущен на :8080")
	http.ListenAndServe(":8080", nil)
}

// Обработчик для /users
func handleUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// ЗАДАНИЕ 1: GET (список)
	if r.Method == http.MethodGet {
		// ЗАДАНИЕ 4: Пагинация и фильтрация
		nameFilter := r.URL.Query().Get("name")
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		if page <= 0 {
			page = 1
		}
		if limit <= 0 {
			limit = 10
		}
		offset := (page - 1) * limit

		// ЗАДАНИЕ 2: SQL-запрос
		query := "SELECT id, name, age FROM users WHERE name LIKE ? LIMIT ? OFFSET ?"
		rows, err := db.Query(query, "%"+nameFilter+"%", limit, offset)

		// ЗАДАНИЕ 3: Обработка ошибок
		if err != nil {
			http.Error(w, "Ошибка БД", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var users []User
		for rows.Next() {
			var u User
			rows.Scan(&u.ID, &u.Name, &u.Age)
			users = append(users, u)
		}

		// ЗАДАНИЕ 3: Проверка ошибок чтения
		if err := rows.Err(); err != nil {
			http.Error(w, "Ошибка чтения", http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(users)
		return
	}

	// ЗАДАНИЕ 1: POST (создать)
	if r.Method == http.MethodPost {
		var u User
		json.NewDecoder(r.Body).Decode(&u)

		// ЗАДАНИЕ 3: Валидация
		if u.Name == "" || u.Age < 0 || u.Age > 150 {
			http.Error(w, "Ошибка: имя пустое или возраст вне диапазона", http.StatusUnprocessableEntity)
			return
		}

		// ЗАДАНИЕ 2: Сохранение в БД
		res, err := db.Exec("INSERT INTO users (name, age) VALUES (?, ?)", u.Name, u.Age)
		if err != nil {
			http.Error(w, "Ошибка БД", http.StatusInternalServerError)
			return
		}
		id, _ := res.LastInsertId()
		u.ID = int(id)

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(u)
	}
}

// Обработчик для /users/{id}
func handleUserByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idStr := strings.TrimPrefix(r.URL.Path, "/users/")
	id, _ := strconv.Atoi(idStr)

	// ЗАДАНИЕ 1: GET (один)
	if r.Method == http.MethodGet {
		var u User
		// ЗАДАНИЕ 2: Поиск в БД
		err := db.QueryRow("SELECT id, name, age FROM users WHERE id = ?", id).Scan(&u.ID, &u.Name, &u.Age)
		// ЗАДАНИЕ 3: Обработка ошибки
		if err == sql.ErrNoRows {
			http.Error(w, "Пользователь не найден", http.StatusNotFound)
			return
		}
		json.NewEncoder(w).Encode(u)
	}

	// ЗАДАНИЕ 1: PUT (обновить)
	if r.Method == http.MethodPut {
		var u User
		json.NewDecoder(r.Body).Decode(&u)
		// ЗАДАНИЕ 2: Обновление в БД
		_, err := db.Exec("UPDATE users SET name = ?, age = ? WHERE id = ?", u.Name, u.Age, id)
		if err != nil {
			http.Error(w, "Ошибка БД", http.StatusInternalServerError)
			return
		}
		fmt.Fprintln(w, "Обновлено")
	}

	// ЗАДАНИЕ 1: DELETE (удалить)
	if r.Method == http.MethodDelete {
		// ЗАДАНИЕ 2: Удаление из БД
		_, err := db.Exec("DELETE FROM users WHERE id = ?", id)
		if err != nil {
			http.Error(w, "Ошибка БД", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

//http://localhost:8080/users
//http://localhost:8080/users?name=ан
//http://localhost:8080/users?page=1&limit=2
//http://localhost:8080/users/1
