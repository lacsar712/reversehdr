package rev

// PairSwap returns a new slice whose first two elements are swapped.
// The caller's slice is not modified.
func PairSwap(s []int) []int {
	out := make([]int, len(s))
	copy(out, s)
	if len(out) >= 2 {
		out[0], out[1] = out[1], out[0]
	}
	return out
}
