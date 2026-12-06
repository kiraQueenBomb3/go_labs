package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

// --- helpers ---

func inputString(scanner *bufio.Scanner, prompt string) string {
	fmt.Print(prompt)
	scanner.Scan()
	return scanner.Text()
}

func inputIntsUntilEmpty(scanner *bufio.Scanner, prompt string) []int {
	fmt.Println(prompt)
	var nums []int
	for {
		scanner.Scan()
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			break
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			fmt.Printf("  %q — не число, пропускаю\n", line)
			continue
		}
		nums = append(nums, n)
	}
	return nums
}

func sortedMapOutput(ages map[string]int) {
	keys := make([]string, 0, len(ages))
	for name := range ages {
		keys = append(keys, name)
	}
	sort.Strings(keys)
	for _, name := range keys {
		fmt.Printf("  %s: %d\n", name, ages[name])
	}
}

// tasks

func AverageAge(ages map[string]int) float64 {
	if len(ages) == 0 {
		return 0
	}
	sum := 0
	for _, age := range ages {
		sum += age
	}
	return float64(sum) / float64(len(ages))
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	// task1
	fmt.Println("task1")
	ages := map[string]int{
		"Алиса": 30,
		"Боб":   25,
		"Чарли": 35,
	}
	ages["Диана"] = 28

	sortedMapOutput(ages)

	// task2
	fmt.Println("task2")
	fmt.Printf("  Средний возраст: %.2f\n", AverageAge(ages))

	// task3
	fmt.Println("task3")
	nameToDelete := inputString(scanner, "  Кого удалить? ")
	if _, ok := ages[nameToDelete]; ok {
		delete(ages, nameToDelete)
		fmt.Printf("  Запись %q удалена\n", nameToDelete)
	} else {
		fmt.Printf("  Записи %q нет в карте\n", nameToDelete)
	}
	sortedMapOutput(ages)

	//task4
	fmt.Println("task4")
	line := inputString(scanner, "  Введите строку: ")
	fmt.Println("  В верхнем регистре:", strings.ToUpper(line))

	// task5
	fmt.Println("task5")
	nums := inputIntsUntilEmpty(scanner, "  Вводите числа (пустая строка — конец):")
	sum := 0
	for _, n := range nums {
		sum += n
	}
	fmt.Printf("  Сумма %d чисел: %d\n", len(nums), sum)

	// task6
	fmt.Println("task6")
	nums2 := inputIntsUntilEmpty(scanner, "  Вводите числа (пустая строка — конец):")
	fmt.Print("  В обратном порядке: ")
	for i := len(nums2) - 1; i >= 0; i-- {
		fmt.Print(nums2[i])
		if i > 0 {
			fmt.Print(" ")
		}
	}
	fmt.Println()
}
