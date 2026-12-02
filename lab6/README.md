# Лабораторная работа 6

## Задания

1. Параллельное выполнение трёх функций через горутины.
2. Каналы: генератор Фибоначчи.
3. `select` для управления каналами.
4. Мьютекс `sync.Mutex` для синхронизации счётчика.
5. Многопоточный калькулятор.
6. Пул воркеров.

## Запуск

Запускать **по одному файлу**, потому что в папке много `package main`:

```bash
go run task1_goroutines.go
go run task2_channels.go
go run task3_select.go
go run task4_mutex.go
go run task5_calculator.go
go run task6_workerpool.go
```
