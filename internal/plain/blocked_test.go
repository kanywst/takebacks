package plain

import "testing"

func TestThisBlocksTheMerge(t *testing.T) {
	t.Fatal("fails on purpose, to see that GitHub blocks the merge")
}
