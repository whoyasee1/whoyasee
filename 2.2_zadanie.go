
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Введите строку S: ")
	S, _ := reader.ReadString('\n')
	S = strings.TrimSpace(S)

	fmt.Print("Введите строку T: ")
	T, _ := reader.ReadString('\n')
	T = strings.TrimSpace(T)

	if len(S) != len(T) {
		fmt.Println(-1)
		return
	}

	n := len(S)
	if n == 0 {
		fmt.Println(0)
		return
	}

	text := S + S[:n-1]
	answer := -1

	for searchFrom := 0; searchFrom < len(text); {
		relativePos := strings.Index(text[searchFrom:], T)
		if relativePos == -1 {
			break
		}

		pos := searchFrom + relativePos
		if pos < n {
			shift := (n - pos) % n
			if answer == -1 || shift < answer {
				answer = shift
			}
		}

		searchFrom = pos + 1
	}

	if answer == -1 {
		fmt.Println(-1)
	} else {
		fmt.Println(answer)
	}
}
