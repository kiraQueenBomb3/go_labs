package main

import (
	"bufio"
	"fmt"
	"os"
	"unicode/utf8"
)

func oddEven(value int) { //task 1
	if value%2 == 0 {
		print("Четное\n")
	} else {
		print("Нечетное\n")
	}
}

func pozNeg(value int) string { // task 2
	if value > 0 {
		return "Positive"
	} else if value < 0 {
		return "Negative"
	} else {
		return "Zero"
	}
}

func task3() {
	println("task3")
	for i := 1; i < 11; i++ {
		println(i)
	}
}

func length(text string) int { // task 4
	return utf8.RuneCountInString(text)
}

type Rectangle struct { // task 5
	width  float64
	height float64
}

func (r Rectangle) Area() float64 {
	return r.width * r.height
}

func average(a, b int) float64 {
	return float64(a+b) / 2
}

func main() {
	var first, second int
	var line string

	fmt.Println("task1")
	fmt.Print("Введите четное или нечетное число:  ")
	fmt.Scan(&first)
	oddEven(first)

	fmt.Println("task2")
	fmt.Print("Введите целое число:  ")
	fmt.Scan(&second)
	fmt.Println(pozNeg(second))

	fmt.Println("task3")
	task3()

	fmt.Println("task4")
	fmt.Print("Введите строку:  ")
	fmt.Scanln()
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		line = scanner.Text()
	}
	fmt.Printf("Длина этой строки составляет %d\n", length(line))

	fmt.Println("task5")
	figure := Rectangle{width: 5, height: 3}
	fmt.Printf("Прямоугольник %vx%v, площадь=%.2f\n", figure.width, figure.height, figure.Area())

	fmt.Println("task6")
	var a, b int
	fmt.Print("Введите 2 целых числа через пробле, а я выведу их среднее:  ")
	fmt.Scan(&a, &b)
	fmt.Printf("\n%f\n", average(a, b))
}
