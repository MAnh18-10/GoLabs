package main

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func handleConnection(conn net.Conn, wg *sync.WaitGroup) {
	defer wg.Done()
	defer conn.Close()

	reader := bufio.NewReader(conn)
	for {
		msg, err := reader.ReadString('\n')
		if err != nil {
			return // клиент отключился
		}
		fmt.Printf("[%s] %s", conn.RemoteAddr(), msg)
		conn.Write([]byte("Получено\n"))
	}
}

func main() {
	ln, err := net.Listen("tcp", ":8084")
	if err != nil {
		panic(err)
	}

	// Перехватываем Ctrl+C
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var wg sync.WaitGroup

	// Горутина, которая ждёт сигнала остановки и закрывает порт
	go func() {
		<-ctx.Done()
		fmt.Println("\nЗавершение сервера... Перестаем принимать новых клиентов.")
		ln.Close()
	}()

	fmt.Println("Сервер на :8084. Нажмите Ctrl+C для остановки.")

	for {
		conn, err := ln.Accept()
		if err != nil {
			break // Порт закрыт, выходим из цикла
		}
		wg.Add(1)
		go handleConnection(conn, &wg)
	}

	// Ждём, пока все активные клиенты завершат работу (максимум 5 секунд)
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		fmt.Println("Все соединения корректно завершены.")
	case <-time.After(5 * time.Second):
		fmt.Println("Таймаут ожидания, принудительное завершение.")
	}
}
