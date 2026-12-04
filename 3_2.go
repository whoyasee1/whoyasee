package main

import "fmt"

func main() {
	fmt.Print("Введите размер массива: ")
	var n int
	fmt.Scan(&n)

	a := make([]int, n)

	fmt.Print("Введите числа: ")
	for i := 0; i < n; i++ {
		fmt.Scan(&a[i])
	}

	result := make([]int, n)
	stack := make([]int, 0)

	for i := n - 1; i >= 0; i-- {
		for len(stack) > 0 && stack[len(stack)-1] >= a[i] {
			stack = stack[:len(stack)-1]
		}

		if len(stack) == 0 {
			result[i] = -1
		} else {
			result[i] = stack[len(stack)-1]
		}

		stack = append(stack, a[i])
	}

	fmt.Print("Результат: ")
	for i, value := range result {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(value)
	}
	fmt.Println()
}
