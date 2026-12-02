package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

// Логирование запросов
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s (%v)", r.Method, r.URL.Path, time.Since(start))
	})
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Главная страница")
	})
	mux.HandleFunc("/about", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "О нас")
	})

	fmt.Println("Сервер с middleware на :8082")
	http.ListenAndServe(":8082", loggingMiddleware(mux))
}

// Для проверки в браузере: http://localhost:8082/ или http://localhost:8082/about
