package main

import (
	"fmt"
	"sort"
)

type Node struct {
	value int
	left  *Node
	right *Node
}

// Вставка элемента в двоичное дерево поиска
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

// Поиск вершин, имеющих только одного ребёнка
func findNodes(root *Node, result *[]int) {
	if root == nil {
		return
	}

	if (root.left == nil && root.right != nil) ||
		(root.left != nil && root.right == nil) {
		*result = append(*result, root.value)
	}

	findNodes(root.left, result)
	findNodes(root.right, result)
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

	result := make([]int, 0)

	findNodes(root, &result)

	// Сортировка по возрастанию
	sort.Ints(result)

	fmt.Println("Вершины с одним ребёнком:")

	for _, v := range result {
		fmt.Print(v, " ")
	}

	fmt.Println()
}
