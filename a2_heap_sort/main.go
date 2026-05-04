package main

import "fmt"

func heapify(a []int, n, i int, verbose bool) {
	largest := i
	left := 2*i + 1
	right := 2*i + 2

	if left < n && a[left] > a[largest] {
		largest = left
	}
	if right < n && a[right] > a[largest] {
		largest = right
	}

	if largest != i {
		if verbose {
			fmt.Printf("  swap a[%d]=%d with a[%d]=%d\n", i, a[i], largest, a[largest])
		}
		a[i], a[largest] = a[largest], a[i]
		heapify(a, n, largest, verbose)
	}
}

func main() {
	a := []int{32, 55, 34, 60, 91, 62, 54, 75, 80, 50}
	n := len(a)

	fmt.Println("Heap Sort")
	fmt.Println("Initial:", a)
	fmt.Println()

	// build Max-Heap
	fmt.Println("Step 1: Build Max-Heap (start from last non-leaf, go up)")
	for i := n/2 - 1; i >= 0; i-- {
		fmt.Printf(" heapify at index %d (value %d):\n", i, a[i])
		heapify(a, n, i, true)
	}
	fmt.Println()
	fmt.Println("Max-Heap:", a)
	fmt.Printf("Root (max) = %d\n\n", a[0])

	// first extract-max
	fmt.Println("Step 2: First extract-max")
	fmt.Printf("  swap root %d with last element %d\n", a[0], a[n-1])
	a[0], a[n-1] = a[n-1], a[0]
	fmt.Printf("  extracted: %d (now fixed at end)\n", a[n-1])
	fmt.Println("  array:", a)
	fmt.Println("  re-heapify remaining:")
	heapify(a, n-1, 0, true)
	fmt.Println("  array:", a)
	fmt.Println()

	// finish sorting silently
	for i := n - 2; i > 0; i-- {
		a[0], a[i] = a[i], a[0]
		heapify(a, i, 0, false)
	}

	fmt.Println("Sorted:", a)
}
