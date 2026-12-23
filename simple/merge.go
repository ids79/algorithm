package simple

func Merge(m1 []int, m2 []int) []int {
	i, j, k := len(m1)-1, len(m2)-1, len(m1)+len(m2)-1
	result := make([]int, k+1)
	for j >= 0 {
		if i >= 0 && m1[i] > m2[j] {
			result[k] = m1[i]
			i--
		} else {
			result[k] = m2[j]
			j--
		}
		k--
	}
	return result
}
