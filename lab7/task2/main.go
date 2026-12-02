package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {
	// Подключаемся к серверу
	conn, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	// Читаем ввод пользователя
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Введите сообщение: ")
	text, _ := reader.ReadString('\n')

	// Отправляем на сервер
	conn.Write([]byte(text))

	// Читаем ответ
	serverReader := bufio.NewReader(conn)
	reply, _ := serverReader.ReadString('\n')
	fmt.Println("Ответ сервера:", reply)
}
