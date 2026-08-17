package rev

// PairSwap swaps the first two elements in place and returns s.
func PairSwap(s []int) []int {
	if len(s) >= 2 {
		s[0], s[1] = s[1], s[0]
	}
	return s
}
