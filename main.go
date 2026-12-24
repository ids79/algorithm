package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/ids79/algorithm/httpserver"
	"github.com/ids79/algorithm/simple"
)

func main() {
	fmt.Println("Quick sort:")
	sl := []int{2, 6, 1, 7, 3, 8, 9, 5, 4, 3, 7, 6}
	simple.QuickSort(sl, func(a, b int) bool { return a < b })
	fmt.Println(sl, "\n")

	fmt.Println("Binary tree:")
	root := &simple.TreeNode[int, string]{Key: 5, Value: "five"}
	root.Insert(3, "three", func(a, b int) int { return a - b })
	root.Insert(7, "seven", func(a, b int) int { return a - b })
	root.Insert(1, "one", func(a, b int) int { return a - b })
	root.Insert(9, "nine", func(a, b int) int { return a - b })
	root.InOrder(func(value string) { fmt.Print(value, ", ") })
	fmt.Println("")
	fmt.Println(root.Search(3, func(a, b int) int { return a - b }))
	fmt.Println(root.Search(8, func(a, b int) int { return a - b }))
	fmt.Println("")

	fmt.Println("Stack:")
	stack := simple.Stack[int]{}
	stack.Push(1)
	stack.Push(2)
	fmt.Println(stack.Pop()) // Выведет: 2 true
	fmt.Println(stack.Pop()) // Выведет: 1 true
	fmt.Println(stack.Pop()) // Выведет: 0 false (стек пуст)
	fmt.Println("")

	fmt.Println("LRU:")
	lru := simple.LruNew(3)
	lru.Set("1", 1)
	lru.Set("2", 2)
	lru.Set("3", 3)
	_ = lru.Set("1", 11)
	lru.Set("4", 4)
	val, is := lru.Get("1")
	fmt.Println(val, is, "\n")

	fmt.Println("Heap:")
	m := []int{4, 1, 6, 2, 9, 3, 5, 8, 7, 7}
	simple.InitHeap(&m)
	fmt.Print(simple.Pop(&m))
	fmt.Print(simple.Pop(&m))
	fmt.Print(simple.Pop(&m))
	simple.Push(&m, 8)
	simple.Push(&m, 7)
	fmt.Print(simple.Pop(&m))
	fmt.Print(simple.Pop(&m))
	fmt.Print(simple.Pop(&m))
	fmt.Println("\n")

	fmt.Println("Merge sort arrays:")
	m1 := []int{0, 1, 3, 5, 7, 8, 10, 15, 20}
	m2 := []int{2, 3, 5, 6, 9, 13, 17, 19, 30}
	fmt.Println(simple.Merge(m1, m2), "\n")

	fmt.Println("scheduler:")
	s := simple.NewScheduler()
	s.Add("a", 4)
	s.Add("b", 8)
	s.Add("c", 8)
	s.Add("d", 6)
	id, ok := s.Pop() // "b", true (приоритет 5, добавлена раньше "c")
	fmt.Println(id, ok)
	id, ok = s.Pop() // "c", true
	fmt.Println(id, ok)
	s.Update("a", 10)
	id, ok = s.Pop() // "a", true
	fmt.Println(id, ok)
	s.Remove("d")    // true
	id, ok = s.Pop() // "", false
	fmt.Println(id, ok)

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	server := httpserver.Start("localhost", "8080", "/about", handler)
	<-ctx.Done()
	httpserver.Close(server)
}

func handler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Hello gues, ver 1.1!"))
}
