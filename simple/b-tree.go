package simple

import "golang.org/x/exp/constraints"

// TreeNode представляет узел в бинарном дереве поиска.
type TreeNode[K constraints.Ordered, T any] struct {
	Key   K
	Value T
	Left  *TreeNode[K, T]
	Right *TreeNode[K, T]
}

// Insert добавляет значение в бинарное дерево поиска.
func (n *TreeNode[K, T]) Insert(key K, value T, compare func(a, b K) int) {
	if compare(key, n.Key) < 0 {
		if n.Left == nil {
			n.Left = &TreeNode[K, T]{Key: key, Value: value}
		} else {
			n.Left.Insert(key, value, compare)
		}
	} else {
		if n.Right == nil {
			n.Right = &TreeNode[K, T]{Key: key, Value: value}
		} else {
			n.Right.Insert(key, value, compare)
		}
	}
}

// InOrder обходит дерево в порядке возрастания.
func (n *TreeNode[K, T]) InOrder(visit func(T)) {
	if n == nil {
		return
	}
	n.Left.InOrder(visit)
	visit(n.Value)
	n.Right.InOrder(visit)
}

func (n *TreeNode[K, T]) Search(key K, compare func(a, b K) int) (T, bool) {
	if n == nil {
		return *new(T), false
	}
	if compare(key, n.Key) < 0 {
		return n.Left.Search(key, compare)
	} else if compare(key, n.Key) > 0 {
		return n.Right.Search(key, compare)
	} else {
		return n.Value, true
	}
}
