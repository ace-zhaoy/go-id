package goid

import "testing"

func TestID3_Generate_duplicate(t *testing.T) { checkConcurrentIDs(t, NewID3().Generate) }

func TestID3_Generate_increment(t *testing.T) {
	var id ID3
	checkIncreasing(t, id.Generate)
}

func TestID3_Generate_43_duplicate(t *testing.T) {
	id := NewID3()
	id.SetBits(43)
	checkConcurrentIDs(t, id.Generate)
}

func TestID3_Generate_43_increment(t *testing.T) {
	id := NewID3()
	id.SetBits(43)
	checkIncreasing(t, id.Generate)
}

func TestID3_SetDelta(t *testing.T) {
	id := NewID3()
	id.SetDelta(32)
	checkSteps(t, id, ResolveID3, 32, 32)
}

func TestID3_SetRandomDelta(t *testing.T) {
	id := NewID3()
	id.SetRandomDelta(32)
	checkSteps(t, id, ResolveID3, 1, 32)
}

func TestID3_LayoutChanges(t *testing.T) {
	id := NewID3()
	id.SetNode(511, 9)
	mustPanic(t, func() { id.SetBits(43) }) // Would leave only one counter bit.
	id.SetNode(2, 3)
	id.SetBits(43)
	first := id.Generate()
	mustPanic(t, func() { id.SetNode(1, 3) })
	mustPanic(t, func() { id.SetNode(2, 4) })
	mustPanic(t, func() { id.SetBits(42) })
	id.SetNode(2, 3)
	id.SetBits(43)
	ts, count := ResolveID3(first, id)
	if ts != first>>10 || first>>7&7 != 2 || count != 1 {
		t.Fatalf("layout changed: ID %d decoded as (%d, %d)", first, ts, count)
	}
}
