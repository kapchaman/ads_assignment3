# ADS Assignment 3 — Algorithms & Data Structures

**Student:** Alikhan Shikhiyev  
**ID:** 254526  
**Variant:** #784

## Dataset
```
[32, 55, 34, 60, 91, 62, 54, 75, 80, 50]
```
- **Primary Target (T1):** 54  
- **Secondary Target (T2):** 50

---

## Project Structure

```
ads_assignment3/
├── go.mod
├── README.md
├── a1_bubble_sort/main.go     — Bubble Sort (3 passes, Early Exit)
├── a2_heap_sort/main.go       — Heap Sort (Max-Heap, Extract-Max)
├── a3_merge_sort/main.go      — Merge Sort (Recursion tree, Merge demo)
├── b1_hashing/main.go         — Hashing with Linear Probing (M=7)
├── b2_linear_search/main.go   — Linear Search for T1=54
└── b3_binary_search/main.go   — Binary Search for T2=50
```

## How to Run

Each task is a standalone Go program. Run each one from the project root:

```bash
go run ./a1_bubble_sort
go run ./a2_heap_sort
go run ./a3_merge_sort
go run ./b1_hashing
go run ./b2_linear_search
go run ./b3_binary_search
```

## Complexity Summary

| Algorithm      | Best       | Average    | Worst      | Space |
|----------------|------------|------------|------------|-------|
| Bubble Sort    | O(n)       | O(n²)      | O(n²)      | O(1)  |
| Heap Sort      | O(n log n) | O(n log n) | O(n log n) | O(1)  |
| Merge Sort     | O(n log n) | O(n log n) | O(n log n) | O(n)  |
| Hash (Insert)  | O(1)*      | O(1)*      | O(n)       | O(M)  |
| Linear Search  | O(1)       | O(n)       | O(n)       | O(1)  |
| Binary Search  | O(1)       | O(log n)   | O(log n)   | O(1)  |

\* amortised, depends on load factor