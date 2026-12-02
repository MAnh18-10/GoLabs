//Калькулятор
package main

import "fmt"

// Структура запроса к калькулятору
type Request struct {
	A, B float64
	Op   string
	Resp chan float64 // персональный канал для ответа
}

// Серверная часть: принимает запросы и отвечает
func calculator(reqs <-chan Request) {
	for r := range reqs {
		var res float64
		switch r.Op {
		case "+":
			res = r.A + r.B
		case "-":
			res = r.A - r.B
		case "*":
			res = r.A * r.B
		case "/":
			if r.B != 0 {
				res = r.A / r.B
			}
		}
		r.Resp <- res // отправляем результат клиенту
	}
}

func main() {
	reqs := make(chan Request)
	go calculator(reqs) // запускаем сервер

	for _, op := range []string{"+", "-", "*", "/"} {
		resp := make(chan float64)
		reqs <- Request{A: 10, B: 8, Op: op, Resp: resp}
		fmt.Printf("10 %s 8 = %.2f\n", op, <-resp)
	}
	close(reqs)
}
