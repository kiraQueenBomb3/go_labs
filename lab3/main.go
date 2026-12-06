package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"lab3/mathutils"
	"lab3/stringutils"
)

func longestString(strs []string) string {
	if len(strs) == 0 {
		return ""
	}
	longest := strs[0]
	for _, s := range strs[1:] {
		if utf8.RuneCountInString(s) > utf8.RuneCountInString(longest) {
			longest = s
		}
	}
	return longest
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("task12")
	fmt.Print("Введите число для факториала: ")
	scanner.Scan()
	n, _ := strconv.Atoi(strings.TrimSpace(scanner.Text()))

	fmt.Printf("%d! = %d\n", n, mathutils.Factorial(n))

	fmt.Println("task3")
	fmt.Print("Введите строку для переворота: ")
	scanner.Scan()
	s := scanner.Text()
	fmt.Printf("Перевёрнутая: %s\n", stringutils.Reverse(s))

	fmt.Println("task4")
	var arr [5]int
	for i := 0; i < len(arr); i++ {
		arr[i] = i * i
	}
	fmt.Println("Массив:", arr)

	fmt.Println("task5")
	slice := arr[1:4]
	fmt.Println("Исходный срез:", slice)

	slice = append(slice, 220, 322)
	fmt.Println("После добавления:", slice)

	i := 4
	slice = append(slice[:i], slice[i+1:]...)
	fmt.Println("После удаления индекса 2:", slice)

	fmt.Println("task6")
	strs := []string{"гооо", "гоооо", "Гоооооо", "Гооооооо"}
	fmt.Println("Срез строк: ", strs)
	fmt.Printf("Самая длинная: %q\n", longestString(strs))
}
