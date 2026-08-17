package rev_test

import (
	"reflect"
	"testing"

	"example.com/reversehdr/internal/rev"
)

// contentEqual reports whether two slices hold the same elements, treating a
// nil slice and an empty slice as equal (only content matters for the contract).
func contentEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestPairSwapPreservesSource is a regression test for bug063: PairSwap must
// not mutate the caller's slice, nor any slice that shares its backing array.
func TestPairSwapPreservesSource(t *testing.T) {
	cases := [][]int{
		{1, 2, 3},
		{1, 2},
		{7},
		{},
		nil,
	}
	for _, src := range cases {
		// Snapshot the input before the call.
		want := make([]int, len(src))
		copy(want, src)

		out := rev.PairSwap(src)

		// The source slice content must be unchanged.
		if !contentEqual(src, want) {
			t.Fatalf("source mutated: got %v, want %v", src, want)
		}
		// The returned slice must not alias the source's backing array:
		// writing to out must not affect src.
		if len(out) > 0 {
			saved := out[0]
			out[0] = out[0] + 1000
			if len(src) > 0 && src[0] == out[0] {
				t.Fatalf("returned slice aliases source backing array: src=%v out=%v", src, out)
			}
			out[0] = saved // restore for the swap check below
		}
	}
}

// TestPairSwapSwapsFirstTwo verifies the returned slice has its first two
// elements swapped while the rest are preserved.
func TestPairSwapSwapsFirstTwo(t *testing.T) {
	cases := []struct {
		in, want []int
	}{
		{[]int{1, 2, 3}, []int{2, 1, 3}},
		{[]int{1, 2}, []int{2, 1}},
		{[]int{5}, []int{5}},
		{[]int{}, []int{}},
		{nil, []int{}},
	}
	for _, c := range cases {
		out := rev.PairSwap(c.in)
		if !reflect.DeepEqual(out, c.want) {
			t.Fatalf("PairSwap(%v) = %v, want %v", c.in, out, c.want)
		}
	}
}
