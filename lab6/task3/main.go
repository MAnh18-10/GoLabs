//Селект
package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	nums := make(chan int)
	parity := make(chan string)

	// Горутина 1: генерирует случайные числа
	go func() {
		for {
			n := rand.Intn(100)
			nums <- n
			time.Sleep(300 * time.Millisecond)
		}
	}()

	// Горутина 2: определяет чётность
	go func() {
		for n := range nums {
			if n%2 == 0 {
				parity <- fmt.Sprintf("%d — чётное", n)
			} else {
				parity <- fmt.Sprintf("%d — нечётное", n)
			}
		}
	}()

	// Принимаем результаты с таймаутом
	for i := 0; i < 10; i++ {
		select {
		case p := <-parity:
			fmt.Println(p)
		case <-time.After(1 * time.Second):
			fmt.Println("Таймаут")
		}
	}
}
