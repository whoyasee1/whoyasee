package main

import "fmt"

const INF = int(1e9)

func main() {
	var n, m int

	fmt.Print("Введите количество площадок и дорог: ")
	fmt.Scan(&n, &m)

	// Создаём матрицу расстояний
	dist := make([][]int, n+1)

	for i := 1; i <= n; i++ {
		dist[i] = make([]int, n+1)

		for j := 1; j <= n; j++ {
			if i == j {
				dist[i][j] = 0
			} else {
				dist[i][j] = INF
			}
		}
	}

	// Ввод дорог
	fmt.Println("Введите дороги (u, v, w):")

	for i := 0; i < m; i++ {
		var u, v, w int
		fmt.Scan(&u, &v, &w)

		if w < dist[u][v] {
			dist[u][v] = w
			dist[v][u] = w
		}
	}

	// Алгоритм Флойда — Уоршелла
	for k := 1; k <= n; k++ {
		for i := 1; i <= n; i++ {
			for j := 1; j <= n; j++ {
				if dist[i][k] != INF && dist[k][j] != INF {
					if dist[i][k]+dist[k][j] < dist[i][j] {
						dist[i][j] = dist[i][k] + dist[k][j]
					}
				}
			}
		}
	}

	// Ищем площадку с минимальным максимальным расстоянием
	answer := 1
	minMax := INF

	for i := 1; i <= n; i++ {
		maxDist := 0

		for j := 1; j <= n; j++ {
			if dist[i][j] > maxDist {
				maxDist = dist[i][j]
			}
		}

		if maxDist < minMax {
			minMax = maxDist
			answer = i
		}
	}

	fmt.Println("Номер площадки:", answer)
}
