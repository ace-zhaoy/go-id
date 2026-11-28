package goid

import "testing"

func TestID2_Generate_duplicate(t *testing.T) { checkConcurrentIDs(t, NewID2().Generate) }

func TestID2_Generate_increment(t *testing.T) {
	var id ID2
	checkIncreasing(t, id.Generate)
}

func TestID2_SetDelta(t *testing.T) {
	id := NewID2()
	id.SetDelta(1024)
	checkSteps(t, id, ResolveID2, 1024, 1024)
}

func TestID2_SetRandomDelta(t *testing.T) {
	id := NewID2()
	id.SetRandomDelta(1024)
	checkSteps(t, id, ResolveID2, 1, 1024)
}
