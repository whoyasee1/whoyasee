package main

import (
 "fmt"
 "math/rand"
 "time"
)

func main() {
 const arraySize = 10
 random := rand.New(rand.NewSource(time.Now().UnixNano()))
 arr := make([]int, arraySize)
 for i := range arr {
  arr[i] = random.Intn(100)
 }

 fmt.Print("Исходный массив: ")
 printArray(arr)
 fmt.Print("Bubble sort: ")
 printArray(bubbleSort(arr))
 fmt.Print("Merge sort: ")
 printArray(mergeSort(arr))
 fmt.Print("Quick sort: ")
 printArray(quickSort(arr))
}

func bubbleSort(arr []int) []int {
 sorted := append([]int(nil), arr...)

 for i := 0; i < len(sorted)-1; i++ {
  swapped := false
  for j := 0; j < len(sorted)-i-1; j++ {
   if sorted[j] > sorted[j+1] {
    sorted[j], sorted[j+1] = sorted[j+1], sorted[j]
    swapped = true
   }
  }
  if !swapped {
   break
  }
 }

 return sorted
}

func mergeSort(arr []int) []int {
 if len(arr) < 2 {
  return append([]int(nil), arr...)
 }

 middle := len(arr) / 2
 left := mergeSort(arr[:middle])
 right := mergeSort(arr[middle:])
 return merge(left, right)
}

func merge(left, right []int) []int {
 merged := make([]int, 0, len(left)+len(right))
 i, j := 0, 0

 for i < len(left) && j < len(right) {
  if left[i] <= right[j] {
   merged = append(merged, left[i])
   i++
  } else {
   merged = append(merged, right[j])
   j++
  }
 }

 merged = append(merged, left[i:]...)
 merged = append(merged, right[j:]...)
 return merged
}

func quickSort(arr []int) []int {
 sorted := append([]int(nil), arr...)
 if len(sorted) < 2 {
  return sorted
 }
 quickSortRange(sorted, 0, len(sorted)-1)
 return sorted
}

func quickSortRange(arr []int, low, high int) {
 i, j := low, high
 pivot := arr[low+(high-low)/2]

 for i <= j {
  for arr[i] < pivot {
   i++
  }
  for arr[j] > pivot {
   j--
  }
  if i <= j {
   arr[i], arr[j] = arr[j], arr[i]
   i++
   j--
  }
 }

 if low < j {
  quickSortRange(arr, low, j)
 }
 if i < high {
  quickSortRange(arr, i, high)
 }
}

func printArray(arr []int) {
 for i, value := range arr {
  if i > 0 {
   fmt.Print(" ")
  }
  fmt.Print(value)
 }
 fmt.Println()
}