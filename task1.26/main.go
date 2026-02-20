package main

import "fmt"

// Интерфейс Sorter для сортировки данных

func main() {

	bSorter := BubbleSort{}
	qSorter := QuickSort{}
	nums := []int{5, 2, 9, 1, 5, 6}
	fmt.Println(sortNumbers(bSorter, nums)) // [1 2 5 5 6 9] (BubbleSort)
	fmt.Println(sortNumbers(qSorter, nums)) // [1 2 5 5 6 9] (QuickSort)

}

type Sorter interface {
	Sort([]int) []int
}

type BubbleSort struct{}
type QuickSort struct{}

func (b BubbleSort) Sort(a []int) []int {
	n := len(a)
	arr := make([]int, n)
	copy(arr, a)

	for i := 0; i < n-1; i++ {
		for j := 0; j < n-1-i; j++ {
			if arr[j] > arr[j+1] {
				arr[j], arr[j+1] = arr[j+1], arr[j]
			}
		}
	}
	return arr
}
func (q QuickSort) Sort(a []int) []int {
	arr := make([]int, len(a))
	copy(arr, a)
	quickSort(arr, 0, len(arr)-1)
	return arr
}

func quickSort(arr []int, low, high int) {
	if low < high {
		p := partition(arr, low, high)
		quickSort(arr, low, p-1)
		quickSort(arr, p+1, high)
	}
}
func partition(arr []int, low, high int) int {
	pivot := arr[high]
	i := low - 1
	for j := low; j < high; j++ {
		if arr[j] < pivot {
			i++
			arr[i], arr[j] = arr[j], arr[i]
		}
	}

	arr[i+1], arr[high] = arr[high], arr[i+1]
	return i + 1
}

func sortNumbers(s Sorter, nums []int) []int {
	return s.Sort(nums)
}
