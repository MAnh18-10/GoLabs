//Каналы
package main

import "fmt"

// Генератор чисел Фибоначчи
func fibonacci(n int, ch chan<- int) {
	a, b := 0, 1
	for i := 0; i < n; i++ {
		ch <- a // отправляем число в канал
		a, b = b, a+b
	}
	close(ch) // закрываем канал, когда числа закончились
}

func main() {
	ch := make(chan int) // создаём канал
	go fibonacci(10, ch) // запускаем генератор в фоне

	// Читаем из канала, пока он не закрыт
	for v := range ch {
		fmt.Println(v)
	}
}
