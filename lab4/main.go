package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Задание 2: средний возраст всех людей в карте
func avgAge(m map[string]int) float64 {
	if len(m) == 0 {
		return 0
	}
	sum := 0
	for _, v := range m {
		sum += v
	}
	return float64(sum) / float64(len(m))
}

// Задание 3: удалить запись из карты по имени
func deleteByName(m map[string]int, name string) {
	delete(m, name)
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	// Задание 1: карта имён и возрастов

	people := map[string]int{
		"Диана": 18,
		"Егор":  30,
		"Вика":  22,
	}
	people["Гриша"] = 28

	fmt.Println("Все записи:")
	for name, age := range people {
		fmt.Printf("  %s: %d\n", name, age)
	}

	// Задание 2: средний возраст
	fmt.Printf("Средний возраст: %.2f\n", avgAge(people))

	// Задание 3: удалить по имени
	fmt.Print("Введите имя для удаления: ")
	line, _ := reader.ReadString('\n')
	name := strings.TrimSpace(line)
	deleteByName(people, name)
	fmt.Println("После удаления:", people)

	// Задание 4: строка в верхнем регистре
	fmt.Print("Введите строку: ")
	line, _ = reader.ReadString('\n')
	fmt.Println("Верхний регистр:", strings.ToUpper(strings.TrimSpace(line)))

	// Задание 5: сумма нескольких чисел
	fmt.Print("Введите числа через пробел: ")
	line, _ = reader.ReadString('\n')
	fields := strings.Fields(line)
	sum := 0
	for _, f := range fields {
		v, err := strconv.Atoi(f)
		if err == nil {
			sum += v
		}
	}
	fmt.Println("Сумма:", sum)

	// Задание 6: массив чисел в обратном порядке
	fmt.Print("Введите числа для реверса через пробел: ")
	line, _ = reader.ReadString('\n')
	fields = strings.Fields(line)
	nums := make([]int, 0, len(fields))
	for _, f := range fields {
		v, err := strconv.Atoi(f)
		if err == nil {
			nums = append(nums, v)
		}
	}
	fmt.Print("В обратном порядке: ")
	for i := len(nums) - 1; i >= 0; i-- {
		fmt.Printf("%d ", nums[i])
	}
	fmt.Println()
}
