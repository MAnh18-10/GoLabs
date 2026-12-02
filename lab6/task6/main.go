//Воркеры
package main

import (
	"fmt"
	"sync"
)

// Воркер: берёт строку из jobs, переворачивает, кладёт в results
func worker(id int, jobs <-chan string, results chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	for j := range jobs {
		runes := []rune(j)
		for i, k := 0, len(runes)-1; i < k; i, k = i+1, k-1 {
			runes[i], runes[k] = runes[k], runes[i]
		}
		results <- fmt.Sprintf("воркер %d: %s", id, string(runes))
	}
}

func main() {
	jobs := make(chan string, 10)
	results := make(chan string, 10)
	var wg sync.WaitGroup

	// 3 воркера
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go worker(i, jobs, results, &wg)
	}

	// Кладём задачи в канал jobs
	go func() {
		for _, s := range []string{"hello", "клубника", "малина", "шоколадка", "bye"} {
			jobs <- s
		}
		close(jobs)
	}()

	// Закрываем results, когда все воркеры закончат
	go func() {
		wg.Wait()
		close(results)
	}()

	// Читаем результаты
	for r := range results {
		fmt.Println(r)
	}
}
