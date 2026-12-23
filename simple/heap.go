package simple

func InitHeap(h *[]int) {
	n := len(*h)
	for i := n/2 - 1; i >= 0; i-- {
		down(h, i, n)
	}
}

func Push(h *[]int, x int) {
	*h = append(*h, x)
	up(h, len(*h)-1)
}

func Pop(h *[]int) int {
	n := len(*h) - 1
	swap(h, 0, n)
	down(h, 0, n)
	p := (*h)[n]
	*h = (*h)[:n]
	return p
}

func Remove(h *[]int, i int) any {
	n := len(*h) - 1
	if n != i {
		swap(h, i, n)
		if !down(h, i, n) {
			up(h, i)
		}
	}
	return (*h)[n]
}

func Fix(h *[]int, i int) {
	if !down(h, i, len(*h)) {
		up(h, i)
	}
}

func swap(h *[]int, i, j int) {
	(*h)[i], (*h)[j] = (*h)[j], (*h)[i]
}

func up(h *[]int, j int) {
	for {
		i := (j - 1) / 2 // parent
		if i == j || (*h)[j] < (*h)[i] {
			break
		}
		swap(h, i, j)
		j = i
	}
}

func down(h *[]int, i0, n int) bool {
	i := i0
	for {
		j1 := 2*i + 1
		if j1 >= n || j1 < 0 { // j1 < 0 after int overflow
			break
		}
		j := j1 // left child
		if j2 := j1 + 1; j2 < n && (*h)[j2] > (*h)[j1] {
			j = j2 // = 2*i + 2  // right child
		}
		if (*h)[j] < (*h)[i] {
			break
		}
		swap(h, i, j)
		i = j
	}
	return i > i0
}
