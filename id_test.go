package goid

import (
	"sync"
	"testing"
)

func checkConcurrentIDs(t *testing.T, generate func() int64) {
	t.Helper()
	const workers, perWorker = 16, 256
	ids := make([]int64, workers*perWorker)
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < len(ids); i += perWorker {
		go func(batch []int64) {
			defer wg.Done()
			<-start
			for j := range batch {
				batch[j] = generate()
			}
		}(ids[i : i+perWorker])
	}
	close(start)
	wg.Wait()
	seen := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			t.Fatalf("duplicate ID: %d", id)
		}
		seen[id] = struct{}{}
	}
}

func checkIncreasing(t *testing.T, generate func() int64) {
	t.Helper()
	var last int64
	for i := 0; i < 4096; i++ {
		id := generate()
		if id <= last || id >= 1<<53 {
			t.Fatalf("ID %d after %d is not increasing or does not fit in 53 bits", id, last)
		}
		last = id
	}
}

func checkSteps[G interface{ Generate() int64 }, C uint16 | uint32](t *testing.T, g G, resolve func(int64, G) (int64, C), min, max C) {
	t.Helper()
	var lastTime int64
	var lastCount C
	for i := 0; i < 512; i++ {
		ts, count := resolve(g.Generate(), g)
		if ts < lastTime || (ts == lastTime && count <= lastCount) {
			t.Fatalf("(%d, %d) did not increase after (%d, %d)", ts, count, lastTime, lastCount)
		}
		step := count
		if ts == lastTime {
			step -= lastCount
		}
		if step < min || step > max {
			t.Fatalf("counter step %d outside [%d, %d]", step, min, max)
		}
		lastTime, lastCount = ts, count
	}
}

func TestID_Generate_duplicate(t *testing.T) { checkConcurrentIDs(t, NewID().Generate) }

func TestID_Generate_increment(t *testing.T) {
	var id ID
	checkIncreasing(t, id.Generate)
}

func TestID_SetDelta(t *testing.T) {
	id := NewID()
	id.SetDelta(64)
	checkSteps(t, id, ResolveID, 64, 64)
}

func TestID_SetRandomDelta(t *testing.T) {
	id := NewID()
	id.SetRandomDelta(1024)
	checkSteps(t, id, ResolveID, 1, 1024)
}

func TestID_SetNode(t *testing.T) {
	id := NewID()
	id.SetNode(2, 4)
	var lt int64
	var lc uint32
	node, nodeBits := id.GetNode()
	for i := 0; i < 512; i++ {
		idV := id.Generate()
		nlt := idV >> 21
		nlc := uint32(idV) & uint32((1<<(21-nodeBits))-1)
		nnode := uint32(idV>>(21-nodeBits)) & uint32((1<<nodeBits)-1)

		if lt > nlt {
			t.Errorf("nlt (%d) < lt (%d)", nlt, lt)
			break
		}
		if lt == nlt && lc >= nlc {
			t.Errorf("nlc (%d) <= lc (%d)", nlc, lc)
			break
		}
		if node != nnode {
			t.Errorf("node (%d) != nnode (%d)", node, nnode)
		}
		lt, lc = nlt, nlc
	}
}
