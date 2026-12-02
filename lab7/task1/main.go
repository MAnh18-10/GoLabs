package main

import (
	"bufio"
	"fmt"
	"net"
)

func main() {
	// Слушаем порт 8080
	ln, err := net.Listen("tcp", ":8080")
	if err != nil {
		panic(err)
	}
	fmt.Println("Сервер слушает порт 8080...")

	for {
		// Ждём подключения клиента
		conn, err := ln.Accept()
		if err != nil {
			continue
		}

		// Обрабатываем клиента в отдельной горутине (асинхронно)
		go func(c net.Conn) {
			defer c.Close()
			reader := bufio.NewReader(c)

			// Читаем сообщение от клиента
			msg, _ := reader.ReadString('\n')
			fmt.Printf("Получено: %s", msg)

			// Отправляем ответ
			c.Write([]byte("Сообщение получено!\n"))
		}(conn)
	}
}
