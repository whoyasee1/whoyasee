package main

import "fmt"

type Node struct {
	value int
	left  *Node
	right *Node
}

// Вставка элемента в дерево
func insert(root *Node, value int) *Node {
	if root == nil {
		return &Node{value: value}
	}

	if value < root.value {
		root.left = insert(root.left, value)
	} else if value > root.value {
		root.right = insert(root.right, value)
	}

	return root
}

// Проверка сбалансированности и вычисление высоты
func checkBalance(root *Node) (int, bool) {
	if root == nil {
		return 0, true
	}

	leftHeight, leftBalanced := checkBalance(root.left)
	rightHeight, rightBalanced := checkBalance(root.right)

	if !leftBalanced || !rightBalanced {
		return 0, false
	}

	diff := leftHeight - rightHeight
	if diff < 0 {
		diff = -diff
	}

	if diff > 1 {
		return 0, false
	}

	if leftHeight > rightHeight {
		return leftHeight + 1, true
	}

	return rightHeight + 1, true
}

func main() {
	var root *Node
	var x int

	fmt.Println("Введите последовательность чисел (0 для завершения):")

	for {
		fmt.Scan(&x)

		if x == 0 {
			break
		}

		root = insert(root, x)
	}

	_, balanced := checkBalance(root)

	if balanced {
		fmt.Println("YES")
	} else {
		fmt.Println("NO")
	}
}
