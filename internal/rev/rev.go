package rev

// PairSwap returns a new slice with the first two elements swapped.
func PairSwap(s []int) []int {
	out := append([]int(nil), s...)
	if len(out) >= 2 {
		out[0], out[1] = out[1], out[0]
	}
	return out
}
