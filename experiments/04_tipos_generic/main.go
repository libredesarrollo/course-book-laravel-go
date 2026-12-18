package main

import "fmt"

// T es el parámetro de tipo genérico; any acepta cualquier tipo.
func First[T any](items []T) (T, bool) {
	var zero T // valor cero de T (0, "", struct vacío, etc.)
	if len(items) == 0 {
		return zero, false
	}
	return items[0], true
}

func main() {
	nums := []int{10, 20, 30}
	if n, ok := First[int](nums); ok {
		fmt.Println("Primer número:", n) // 10
	}

	words := []string{"go", "laravel"}
	// En muchos casos Go también puede inferir [string] sin escribirlo:
	if w, ok := First(words); ok {
		fmt.Println("Primera palabra:", w) // go
	}

	var empty []int
	if _, ok := First[int](empty); !ok {
		fmt.Println("Slice vacío")
	}
}
