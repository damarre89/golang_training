package main

import "fmt"

func Swap(arr []int, i int) {
	arr[i], arr[i+1] = arr[i+1], arr[i]
}

func BubbleSort(arr []int) {
	n := len(arr)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if arr[j] > arr[j+1] {
				Swap(arr, j)
			}
		}
	}
}

func main() {
	var arr [10]int
	for i := range 10 {
		fmt.Print("Enter an integer: ")
		fmt.Scanf("%d", &arr[i])
	}
	BubbleSort(arr[:])
	fmt.Println("The array is:", arr)
}
