package main

import (
	"fmt"
	"time"
)

// текущая дата и время
func date_time() {
	now := time.Now()
	fmt.Println("Текущая дата и время:", now.Format("02.01.2006 15:04:05"))
}

// переменные разных типов
func task2() {
	var i int = 42
	var f float64 = 3.14
	var s string = "Привет, Go!"
	var b bool = true

	fmt.Printf("int:     %d\n", i)
	fmt.Printf("float64: %.2f\n", f)
	fmt.Printf("string:  %s\n", s)
	fmt.Printf("bool:    %t\n", b)
}

// краткая форма объявления
func task3() {
	i := 100
	f := 2.718
	s := "короткая форма"
	b := false

	fmt.Println(i, f, s, b)
	fmt.Printf("Типы: %T, %T, %T, %T\n", i, f, s, b)
}

// арифметические операции
func maths_stuff() {
	a, b := 17, 5

	fmt.Printf("%d + %d = %d\n", a, b, a+b)
	fmt.Printf("%d - %d = %d\n", a, b, a-b)
	fmt.Printf("%d * %d = %d\n", a, b, a*b)
	fmt.Printf("%d / %d = %d (целочисленное)\n", a, b, a/b)
	fmt.Printf("%d %% %d = %d (остаток)\n", a, b, a%b)
}

// сумма и разность 2 флотов
func sumAndDiff() {
	var a, b float64
	fmt.Print("Введите 2 числа через пробел:\n")
	fmt.Scan(&a, &b)

	sum := a + b
	diff := a - b
	fmt.Printf("Сумма:   %.2f\n", sum)
	fmt.Printf("Разность:   %.2f\n", diff)
}

// аверага 3 флотов
func avg() {
	var a, b, c float64
	fmt.Print("Введите три числа через пробел: ")
	fmt.Scan(&a, &b, &c)

	fmt.Printf("Среднее значение: %.4f\n", (a+b+c)/3)
}

func main() {
	date_time()
	task2()
	task3()
	maths_stuff()
	sumAndDiff()
	avg()
}
