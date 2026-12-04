package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Введите строку из скобок: ")
	s, _ := reader.ReadString('\n')
	s = strings.TrimSpace(s)

	open := 0
	deleted := 0

	for _, ch := range s {
		if ch == '(' {
			open++
		} else if ch == ')' {
			if open > 0 {
				open--
			} else {
				deleted++
			}
		}
	}

	deleted += open

	fmt.Println("Минимальное количество удалений:", deleted)
}
