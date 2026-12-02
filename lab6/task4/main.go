//Мьютекс
package main

import (
	"fmt"
	"sync"
)

// Счётчик с защитой от гонки данных
type Counter struct {
	mu sync.Mutex
	v  int
}

// Метод увеличения счётчика на 1
func (c *Counter) Inc(wg *sync.WaitGroup) {
	defer wg.Done()
	c.mu.Lock()   
	c.v++         
	c.mu.Unlock() 
}

func main() {
	c := Counter{}
	var wg sync.WaitGroup

	// 1000 горутин одновременно увеличивают счётчик
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go c.Inc(&wg)
	}

	wg.Wait()
	fmt.Println("Счётчик:", c.v) // ожидаем 1000
}
