package simple

func QuickSort[T any](sl []T, compare func(a, b T) bool) {
	if len(sl) < 2 {
		return
	}
	left, right := 0, len(sl)-1
	for i := range sl {
		if compare(sl[i], sl[right]) {
			sl[i], sl[left] = sl[left], sl[i]
			left++
		}
	}
	sl[left], sl[right] = sl[right], sl[left]
	QuickSort(sl[:left], compare)
	QuickSort(sl[left+1:], compare)
}
