package main

import "fmt"

func main() {
	a := []int{32, 55, 34, 60, 91, 62, 54, 75, 80, 50}
	target := 54 // Primary Target T1

	fmt.Println("Linear Search")
	fmt.Println("Array:", a)
	fmt.Println("Target:", target)
	fmt.Println()

	comparisons := 0
	found := -1

	for i, v := range a {
		comparisons++
		if v == target {
			fmt.Printf("  compare a[%d]=%d with %d -> MATCH!\n", i, v, target)
			found = i
			break
		}
		fmt.Printf("  compare a[%d]=%d with %d -> no\n", i, v, target)
	}

	fmt.Println()
	if found != -1 {
		fmt.Printf("Found %d at index %d\n", target, found)
	} else {
		fmt.Printf("%d not found\n", target)
	}
	fmt.Printf("Comparisons made: %d\n", comparisons)
	fmt.Println()
	fmt.Printf("Average-case complexity: O(n)\n")
	fmt.Printf("  On average we check n/2 = %d/2 = %.0f elements.\n",
		len(a), float64(len(a))/2)
}
