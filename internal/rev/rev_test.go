package rev_test

import (
	"testing"
	"example.com/reversehdr/internal/rev"
)

func TestPairSwapNoMutate(t *testing.T) {
	s := []int{1, 2, 3}
	out := rev.PairSwap(s)
	if out[0] != 2 || out[1] != 1 {
		t.Fatalf("out=%v", out)
	}
	if s[0] != 1 || s[1] != 2 {
		t.Fatalf("source mutated: %v", s)
	}
}
