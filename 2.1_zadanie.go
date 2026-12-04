
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Построение префикс-функции
func prefixFunction(s string) []int {
	n := len(s)
	p := make([]int, n)

	for i := 1; i < n; i++ {
		j := p[i-1]

		for j > 0 && s[i] != s[j] {
			j = p[j-1]
		}

		if s[i] == s[j] {
			j++
		}

		p[i] = j
	}

	return p
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Введите строку S: ")
	S, _ := reader.ReadString('\n')
	S = strings.TrimSpace(S)

	fmt.Print("Введите строку T: ")
	T, _ := reader.ReadString('\n')
	T = strings.TrimSpace(T)

	n := len(S)
	m := len(T)

	p := prefixFunction(T)
	j := 0

	for i := 0; i < n; i++ {
		for j > 0 && S[i] != T[j] {
			j = p[j-1]
		}

		if S[i] == T[j] {
			j++
		}

		if j == m {
			fmt.Print(i - m + 1, " ")
			j = p[j-1]
		}
	}
}
