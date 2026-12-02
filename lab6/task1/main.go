//Горутины
package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// Первая функция: расчёт факториала
func factorial(n int) {
	res := 1
	for i := 2; i <= n; i++ {
		res *= i
		time.Sleep(50 * time.Millisecond) // пауза, чтобы сымитировать долгую работу
	}
	fmt.Println("[факториал] результат:", res)
}

// Вторая функция: генерация случайных чисел
func randomNums() {
	for i := 0; i < 5; i++ {
		fmt.Println("[случайное] число:", rand.Intn(100))
		time.Sleep(80 * time.Millisecond)
	}
}

// Третья функция: вычисление суммы числового ряда
func seriesSum(n int) {
	sum := 0.0
	for i := 1; i <= n; i++ {
		sum += 1.0 / float64(i)
		time.Sleep(40 * time.Millisecond)
	}
	fmt.Printf("[ряд] сумма: %.4f\n", sum)
}

func main() {
	var wg sync.WaitGroup // счётчик для ожидания горутин
	wg.Add(3)             // говорим, что будет 3 задачи

	// Запускаем три функции параллельно
	go func() { defer wg.Done(); factorial(10) }()
	go func() { defer wg.Done(); randomNums() }()
	go func() { defer wg.Done(); seriesSum(10) }()

	wg.Wait() // ждём завершения всех трёх задач
	fmt.Println("Все горутины завершены")
}
