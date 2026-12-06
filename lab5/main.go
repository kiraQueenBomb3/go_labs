package main

import (
	"fmt"
	"math"
)

// Задание 1–2

type Person struct {
	Name string
	Age  int
}

// Info выводит информацию о человеке.
func (p Person) Info() {
	fmt.Printf("%s, возраст: %d\n", p.Name, p.Age)
}

// Birthday увеличивает возраст на 1 год
func (p *Person) Birthday() {
	p.Age++
}

// Задание 3

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

// Задание 4

type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

// Shape — любой тип, у которого есть метод Area() float64.
type Shape interface {
	Area() float64
}

// Задание 5

// PrintAreas выводит площадь каждого объекта в срезе.
func PrintAreas(shapes []Shape) {
	for i, s := range shapes {
		fmt.Printf("  Фигура %d: площадь = %.2f\n", i+1, s.Area())
	}
}

// Задание 6

type Book struct {
	Title  string
	Author string
	Year   int
}

// String реализует fmt.Stringer — теперь Book можно печатать через %v/%s.
func (b Book) String() string {
	return fmt.Sprintf("«%s» — %s (%d)", b.Title, b.Author, b.Year)
}

func main() {
	// task1: Person.Info
	fmt.Println("task1")
	p := Person{Name: "Алиса", Age: 30}
	p.Info()

	//task2: Birthday
	fmt.Println("task2")
	p.Birthday()
	p.Info() // возраст увеличился
	p.Birthday()
	p.Info()

	// task3: Circle.Area
	fmt.Println("task3")
	c := Circle{Radius: 5}
	fmt.Printf("  Круг радиуса %.1f: площадь = %.2f\n", c.Radius, c.Area())

	// task4: Shape interface
	fmt.Println("task4")
	var s1 Shape = Rectangle{Width: 4, Height: 3}
	var s2 Shape = Circle{Radius: 2}
	fmt.Printf("  Rectangle.Area() = %.2f\n", s1.Area())
	fmt.Printf("  Circle.Area()    = %.2f\n", s2.Area())

	//task5: срез интерфейсов
	fmt.Println("task5")
	shapes := []Shape{
		Rectangle{Width: 4, Height: 3},
		Circle{Radius: 2},
		Rectangle{Width: 10, Height: 1},
	}
	PrintAreas(shapes)

	// task6: Stringer
	fmt.Println("task6")
	b := Book{Title: "Мастер и Маргарита", Author: "М. Булгаков", Year: 1967}
	fmt.Println("  Через Println:", b)            // Println сам вызовет String()
	fmt.Printf("  Через %%v:      %v\n", b)       // %v тоже вызовет String()
	fmt.Printf("  Через %%s:      %s\n", b)       // %s тоже
	fmt.Printf("  Без Stringer:  %+v\n", struct { // демонстрация «голой» структуры
		Title  string
		Author string
		Year   int
	}{b.Title, b.Author, b.Year})
}
