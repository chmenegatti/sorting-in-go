package main

import (
	"math/rand"
	"sort"
	"testing"
)

//================================================================
// 1. IMPLEMENTAÇÕES DOS ALGORITMOS DE ORDENAÇÃO
//================================================================

// --- Bubble Sort ---
func BubbleSort(data []int) {
	n := len(data)
	for i := 0; i < n-1; i++ {
		swapped := false
		for j := 0; j < n-i-1; j++ {
			if data[j] > data[j+1] {
				data[j], data[j+1] = data[j+1], data[j]
				swapped = true
			}
		}
		if !swapped {
			break
		}
	}
}

// --- Selection Sort ---
func SelectionSort(data []int) {
	n := len(data)
	for i := 0; i < n-1; i++ {
		minIndex := i
		for j := i + 1; j < n; j++ {
			if data[j] < data[minIndex] {
				minIndex = j
			}
		}
		data[i], data[minIndex] = data[minIndex], data[i]
	}
}

// --- Quick Sort ---
func QuickSort(data []int) {
	if len(data) < 2 {
		return
	}
	left, right := 0, len(data)-1
	// Escolha de pivô simples para o exemplo
	pivotIndex := rand.Intn(len(data))
	data[pivotIndex], data[right] = data[right], data[pivotIndex]

	for i := range data {
		if data[i] < data[right] {
			data[i], data[left] = data[left], data[i]
			left++
		}
	}
	data[left], data[right] = data[right], data[left]
	QuickSort(data[:left])
	QuickSort(data[left+1:])
}

// --- Merge Sort ---
// Note que este retorna um novo slice, diferente dos outros (in-place)
func MergeSort(data []int) []int {
	if len(data) < 2 {
		return data
	}
	mid := len(data) / 2
	left := MergeSort(data[:mid])
	right := MergeSort(data[mid:])
	return merge(left, right)
}

func merge(left, right []int) []int {
	size, i, j := len(left)+len(right), 0, 0
	slice := make([]int, size)
	for k := 0; k < size; k++ {
		if i > len(left)-1 && j <= len(right)-1 {
			slice[k] = right[j]
			j++
		} else if j > len(right)-1 && i <= len(left)-1 {
			slice[k] = left[i]
			i++
		} else if left[i] < right[j] {
			slice[k] = left[i]
			i++
		} else {
			slice[k] = right[j]
			j++
		}
	}
	return slice
}

// --- Heap Sort ---
func HeapSort(data []int) {
	n := len(data)
	for i := n/2 - 1; i >= 0; i-- {
		heapify(data, n, i)
	}
	for i := n - 1; i > 0; i-- {
		data[0], data[i] = data[i], data[0]
		heapify(data, i, 0)
	}
}

func heapify(arr []int, n, i int) {
	largest := i
	l, r := 2*i+1, 2*i+2
	if l < n && arr[l] > arr[largest] {
		largest = l
	}
	if r < n && arr[r] > arr[largest] {
		largest = r
	}
	if largest != i {
		arr[i], arr[largest] = arr[largest], arr[i]
		heapify(arr, n, largest)
	}
}

// --- Radix Sort ---
func RadixSort(data []int) {
	if len(data) == 0 {
		return
	}
	max := data[0]
	for _, v := range data {
		if v > max {
			max = v
		}
	}
	for exp := 1; max/exp > 0; exp *= 10 {
		countSort(data, exp)
	}
}

func countSort(data []int, exp int) {
	n := len(data)
	output := make([]int, n)
	count := make([]int, 10)

	for i := 0; i < n; i++ {
		index := (data[i] / exp) % 10
		count[index]++
	}
	for i := 1; i < 10; i++ {
		count[i] += count[i-1]
	}
	for i := n - 1; i >= 0; i-- {
		index := (data[i] / exp) % 10
		output[count[index]-1] = data[i]
		count[index]--
	}
	for i := 0; i < n; i++ {
		data[i] = output[i]
	}
}

//================================================================
// 2. FUNÇÕES AUXILIARES PARA O BENCHMARK
//================================================================

// Gera um slice de inteiros com tamanho e valores aleatórios
func generateSlice(size int) []int {
	slice := make([]int, size)
	for i := range slice {
		// Usamos size como limite superior para manter os números gerenciáveis para o Radix Sort
		slice[i] = rand.Intn(size)
	}
	return slice
}

// Função de benchmark genérica para algoritmos "in-place"
func benchmarkInPlaceSort(b *testing.B, sortFunc func([]int), size int) {
	for n := 0; n < b.N; n++ {
		b.StopTimer()
		data := generateSlice(size)
		b.StartTimer()
		sortFunc(data)
	}
}

// Função de benchmark específica para o MergeSort, que retorna um novo slice
func benchmarkMergeSort(b *testing.B, size int) {
	for n := 0; n < b.N; n++ {
		b.StopTimer()
		data := generateSlice(size)
		b.StartTimer()
		_ = MergeSort(data) // O resultado é descartado, mas a operação é executada
	}
}

//================================================================
// 3. FUNÇÕES DE BENCHMARK (1K, 10K, 100K)
//================================================================

const (
	size1k   = 1000
	size10k  = 10000
	size100k = 100000
)

// --- Go Nativo (sort.Ints) ---
func BenchmarkGoSort1k(b *testing.B)   { benchmarkInPlaceSort(b, sort.Ints, size1k) }
func BenchmarkGoSort10k(b *testing.B)  { benchmarkInPlaceSort(b, sort.Ints, size10k) }
func BenchmarkGoSort100k(b *testing.B) { benchmarkInPlaceSort(b, sort.Ints, size100k) }

// --- Quick Sort ---
func BenchmarkQuickSort1k(b *testing.B)   { benchmarkInPlaceSort(b, QuickSort, size1k) }
func BenchmarkQuickSort10k(b *testing.B)  { benchmarkInPlaceSort(b, QuickSort, size10k) }
func BenchmarkQuickSort100k(b *testing.B) { benchmarkInPlaceSort(b, QuickSort, size100k) }

// --- Heap Sort ---
func BenchmarkHeapSort1k(b *testing.B)   { benchmarkInPlaceSort(b, HeapSort, size1k) }
func BenchmarkHeapSort10k(b *testing.B)  { benchmarkInPlaceSort(b, HeapSort, size10k) }
func BenchmarkHeapSort100k(b *testing.B) { benchmarkInPlaceSort(b, HeapSort, size100k) }

// --- Radix Sort ---
func BenchmarkRadixSort1k(b *testing.B)   { benchmarkInPlaceSort(b, RadixSort, size1k) }
func BenchmarkRadixSort10k(b *testing.B)  { benchmarkInPlaceSort(b, RadixSort, size10k) }
func BenchmarkRadixSort100k(b *testing.B) { benchmarkInPlaceSort(b, RadixSort, size100k) }

// --- Merge Sort ---
func BenchmarkMergeSort1k(b *testing.B)   { benchmarkMergeSort(b, size1k) }
func BenchmarkMergeSort10k(b *testing.B)  { benchmarkMergeSort(b, size10k) }
func BenchmarkMergeSort100k(b *testing.B) { benchmarkMergeSort(b, size100k) }

// --- Selection Sort ---
func BenchmarkSelectionSort1k(b *testing.B)   { benchmarkInPlaceSort(b, SelectionSort, size1k) }
func BenchmarkSelectionSort10k(b *testing.B)  { benchmarkInPlaceSort(b, SelectionSort, size10k) }
func BenchmarkSelectionSort100k(b *testing.B) { benchmarkInPlaceSort(b, SelectionSort, size100k) }

// --- Bubble Sort ---
func BenchmarkBubbleSort1k(b *testing.B)   { benchmarkInPlaceSort(b, BubbleSort, size1k) }
func BenchmarkBubbleSort10k(b *testing.B)  { benchmarkInPlaceSort(b, BubbleSort, size10k) }
func BenchmarkBubbleSort100k(b *testing.B) { benchmarkInPlaceSort(b, BubbleSort, size100k) }
