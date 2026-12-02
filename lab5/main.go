package main

import (
	"fmt"
	"math"
)

// Задания 1-2: Person с методом Info и Birthday
type Person struct {
	Name string
	Age  int
}

// Info возвращает строку с информацией о человеке
func (p Person) Info() string {
	return fmt.Sprintf("%s, %d лет", p.Name, p.Age)
}

// Birthday увеличивает возраст на 1.
func (p *Person) Birthday() {
	p.Age++
}

// Задание 3: Circle с методом Area
type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

// Задание 4: интерфейс Shape и Rectangle
type Shape interface {
	Area() float64
}

type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

// Задание 5: функция, принимающая срез Shape
func printAreas(shapes []Shape) {
	for _, s := range shapes {
		fmt.Printf("Площадь: %.2f\n", s.Area())
	}
}

// Задание 6: интерфейс Stringer для Book
type Book struct {
	Title  string
	Author string
	Year   int
}

func (b Book) String() string {
	return fmt.Sprintf("«%s» — %s (%d)", b.Title, b.Author, b.Year)
}

// main
func main() {
	// Задания 1-2
	p := Person{Name: "Диана", Age: 18}
	fmt.Println(p.Info())
	p.Birthday()
	fmt.Println("После дня рождения:", p.Info())

	// Задание 3
	c := Circle{Radius: 5}
	fmt.Printf("Площадь круга: %.2f\n", c.Area())

	// Задания 4-5
	shapes := []Shape{
		Rectangle{Width: 4, Height: 6},
		Circle{Radius: 3},
	}
	printAreas(shapes)

	// Задание 6
	b := Book{Title: "Ёжик в тумане", Author: "С. Г. Козлов", Year: 1975}
	fmt.Println(b.String())
}
