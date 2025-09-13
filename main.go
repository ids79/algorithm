package main

import (
	"fmt"

	"github.com/ids79/algorithm/simple"
)

func main() {

	sl := []int{2, 6, 1, 7, 3, 8, 9, 5, 4}
	simple.QuickSort(sl, func(a, b int) bool { return a < b })
	fmt.Println("Quick sort:")
	fmt.Println(sl)

	root := &simple.TreeNode[int, string]{Key: 5, Value: "five"}
	root.Insert(3, "three", func(a, b int) int { return a - b })
	root.Insert(7, "seven", func(a, b int) int { return a - b })
	root.Insert(1, "one", func(a, b int) int { return a - b })
	root.Insert(9, "nine", func(a, b int) int { return a - b })
	fmt.Println("Binary tree:")
	root.InOrder(func(value string) {
		fmt.Print(value, ", ")
	})
	fmt.Println("")
	fmt.Println(root.Search(3, func(a, b int) int { return a - b }))
	fmt.Println(root.Search(8, func(a, b int) int { return a - b }))

	fmt.Println("Stack:")
	stack := simple.Stack[int]{}
	stack.Push(1)
	stack.Push(2)
	fmt.Println(stack.Pop()) // Выведет: 2 true
	fmt.Println(stack.Pop()) // Выведет: 1 true
	fmt.Println(stack.Pop()) // Выведет: 0 false (стек пуст)

	var f []int
	var s struct{}
	if f == nil {
		fmt.Println(f)
	}
	fmt.Println(s)
}
