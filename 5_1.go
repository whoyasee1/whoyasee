package main

import (
	"fmt"
	"sort"
)

const INF = int(1e9)

type Edge struct {
	to   int
	time int
}

type City struct {
	number int
	time   int
}

// Алгоритм Дейкстры
func dijkstra(n, start int, graph [][]Edge) []int {
	dist := make([]int, n+1)
	used := make([]bool, n+1)

	for i := 1; i <= n; i++ {
		dist[i] = INF
	}

	dist[start] = 0

	for i := 1; i <= n; i++ {
		v := -1

		for j := 1; j <= n; j++ {
			if !used[j] && (v == -1 || dist[j] < dist[v]) {
				v = j
			}
		}

		if v == -1 || dist[v] == INF {
			break
		}

		used[v] = true

		for _, edge := range graph[v] {
			if dist[v]+edge.time < dist[edge.to] {
				dist[edge.to] = dist[v] + edge.time
			}
		}
	}

	return dist
}

func main() {
	var n, m, k, c int

	fmt.Print("Введите N, M, K и C: ")
	fmt.Scan(&n, &m, &k, &c)

	cities := make([]int, k)

	fmt.Println("Введите номера городов:")
	for i := 0; i < k; i++ {
		fmt.Scan(&cities[i])
	}

	graph := make([][]Edge, n+1)

	fmt.Println("Введите дороги (U, V, T):")
	for i := 0; i < m; i++ {
		var u, v, t int
		fmt.Scan(&u, &v, &t)

		graph[u] = append(graph[u], Edge{v, t})
		graph[v] = append(graph[v], Edge{u, t})
	}

	dist := dijkstra(n, c, graph)

	result := make([]City, k)

	for i := 0; i < k; i++ {
		result[i] = City{
			number: cities[i],
			time:   dist[cities[i]],
		}
	}

	// Сортировка по времени прибытия
	sort.Slice(result, func(i, j int) bool {
		if result[i].time == result[j].time {
			return result[i].number < result[j].number
		}
		return result[i].time < result[j].time
	})

	fmt.Println("Порядок прибытия грузовиков:")

	for _, city := range result {
		fmt.Println(city.number, city.time)
	}
}
