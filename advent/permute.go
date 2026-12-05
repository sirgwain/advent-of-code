package advent

// HeapPermute uses heap's permutation algorithm to generate every combination of a slice
// and call a visit function for each combo
func HeapPermute[T any](slice []T, n int, visit func(perm []T)) {
	if n == 1 {
		visit(slice)
		return
	}
	for i := range n {
		HeapPermute(slice, n-1, visit)
		if n%2 == 1 {
			slice[0], slice[n-1] = slice[n-1], slice[0]
		} else {
			slice[i], slice[n-1] = slice[n-1], slice[i]
		}
	}
}

// Product calls visit with every length-k sequence drawn from items, repeats allowed (n^k total).
func Product[T any](items []T, k int, visit func(seq []T) bool) {
	if len(items) == 0 {
		return
	}
	idx := make([]int, k)
	seq := make([]T, k)
	for {
		for i, j := range idx {
			seq[i] = items[j]
		}
		// break out if visit returns false
		if !visit(seq) {
			break
		}
		// increment the odometer from the rightmost position
		i := k - 1
		for ; i >= 0; i-- {
			idx[i]++
			if idx[i] < len(items) {
				break
			}
			idx[i] = 0
		}
		if i < 0 {
			return
		}
	}
}
