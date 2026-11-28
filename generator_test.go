package goid

import (
	"testing"
	"time"
)

func mustPanic(t *testing.T, f func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatal("expected a panic")
		}
	}()
	f()
}

func TestTimestampLimits(t *testing.T) {
	for _, tc := range []struct {
		name string
		bits uint8
		unit time.Duration
	}{
		{"ID", 32, time.Second}, {"ID2", 33, time.Second},
		{"ID3-42", 42, time.Millisecond}, {"ID3-43", 43, time.Millisecond},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var g generator
			g.setDelta(tc.bits, 1<<(53-tc.bits)-1)
			ts := int64(1<<tc.bits - 1)
			clk := clock{now: func() time.Time {
				if tc.unit == time.Millisecond {
					return time.UnixMilli(ts)
				}
				return time.Unix(ts, 0)
			}}
			next := func() int64 { return g.generate(tc.bits, tc.unit, clk) }
			if id := next(); id != 1<<53-1 {
				t.Fatalf("last representable ID = %d, want %d", id, int64(1<<53-1))
			}
			ts++
			mustPanic(t, func() { next() })
			ts = -1
			mustPanic(t, func() { next() })
		})
	}
}

func TestCounterExhaustion(t *testing.T) {
	id := NewID2()
	id.SetDelta(3)
	id.SetNode(7, 18) // Two counter bits.
	mustPanic(t, func() { id.SetDelta(4) })
	mustPanic(t, func() { id.SetRandomDelta(4) })
	reads := 0
	clk := clock{now: func() time.Time {
		reads++
		if reads <= 2 {
			return time.Unix(100, 0)
		}
		return time.Unix(101, 0)
	}}
	for _, ts := range []int64{100, 101} {
		raw := id.generate(id2TimeBits, time.Second, clk)
		if want := ts<<20 | 7<<2 | 3; raw != want {
			t.Fatalf("ID = %d, want %d", raw, want)
		}
		if got, count := ResolveID2(raw, id); got != ts || count != 3 {
			t.Fatalf("decoded (%d, %d), want (%d, 3)", got, count, ts)
		}
	}
}

func TestClockRollback(t *testing.T) {
	id := NewID3()
	id.SetNTPServer("test-clock")
	const start = 10_000
	local, network := int64(start), int64(start)
	clk := clock{
		now: func() time.Time { return time.UnixMilli(local) },
		network: func(server string) (time.Time, error) {
			if server != "test-clock" {
				t.Fatalf("wrong NTP server: %q", server)
			}
			return time.UnixMilli(network), nil
		},
	}
	next := func() int64 { return id.generate(id3TimeBits, time.Millisecond, clk) }
	first := next()
	local -= 4000
	if got := next(); got != first+1 {
		t.Fatalf("NTP recovery reissued or skipped an ID: %d after %d", got, first)
	}
	network--
	mustPanic(t, func() { next() })
	network = 1 << 42
	mustPanic(t, func() { next() })
	id.SetNTPServer("")
	mustPanic(t, func() { next() })
}

func TestShortRollbackWait(t *testing.T) {
	id := NewID3()
	id.SetMaxBacktrackWait(5 * time.Millisecond)
	id.SetNTPServer("test-clock")
	calls := 0
	clk := clock{
		now: func() time.Time {
			calls++
			if calls > 16 {
				t.Fatal("clock is still being polled past the rollback wait limit")
			}
			switch calls {
			case 1, 3:
				return time.UnixMilli(1000)
			default:
				return time.UnixMilli(999)
			}
		},
		network: func(string) (time.Time, error) { return time.UnixMilli(1001), nil },
	}
	next := func() int64 { return id.generate(id3TimeBits, time.Millisecond, clk) }
	first := next()
	if second := next(); second != first+1 {
		t.Fatalf("short rollback did not wait for the clock to catch up: %d after %d", second, first)
	}
	if ts, count := ResolveID3(next(), id); ts != 1001 || count != 1 {
		t.Fatalf("stalled clock did not fall back to NTP: got (%d, %d)", ts, count)
	}
}

func TestConcurrentConfiguration(t *testing.T) {
	id := NewID2()
	mustPanic(t, func() { id.SetMaxBacktrackWait(-time.Second) })
	id.SetNode(2, 3)
	start := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		<-start
		for i := 0; i < 512; i++ {
			id.SetDelta(uint32(i%2 + 1))
			id.SetRandomDelta(uint32(i%3 + 1))
			id.SetNode(2, 3)
			id.SetNTPServer("test-clock")
			id.SetMaxBacktrackWait(time.Second)
		}
	}()
	close(start)
	defer func() { <-done }()
	clk := clock{now: func() time.Time { return time.Unix(100, 0) }}
	var last int64
	for i := 0; i < 1024; i++ {
		raw := id.generate(id2TimeBits, time.Second, clk)
		ts, count := ResolveID2(raw, id)
		if raw <= last || ts != raw>>20 || raw>>17&7 != 2 || count == 0 {
			t.Fatalf("invalid ID with concurrent configuration: %d after %d", raw, last)
		}
		last = raw
	}
}

func TestDeltaUpdateOnCASRetry(t *testing.T) {
	var id ID2
	now := time.Unix(100, 0)
	fixed := clock{now: func() time.Time { return now }}
	first := id.generate(id2TimeBits, time.Second, fixed)

	ready, resume := make(chan struct{}), make(chan struct{})
	done := make(chan int64, 1)
	go func() {
		firstRead := true
		clk := clock{now: func() time.Time {
			if firstRead {
				firstRead = false
				close(ready)
				<-resume
			}
			return now
		}}
		done <- id.generate(id2TimeBits, time.Second, clk)
	}()

	<-ready
	id.SetDelta(5)
	second := id.generate(id2TimeBits, time.Second, fixed)
	close(resume)
	third := <-done
	if second-first != 5 || third-second != 5 {
		t.Fatalf("counter steps after SetDelta(5): %d, %d; want 5, 5", second-first, third-second)
	}
}

func TestRollbackConfigUpdateOnRetry(t *testing.T) {
	var id ID3
	id.SetMaxBacktrackWait(time.Hour)
	id.SetNTPServer("old")
	now := time.UnixMilli(1000)
	first := id.generate(id3TimeBits, time.Millisecond, clock{now: func() time.Time { return now }})

	reads := 0
	var queried string
	clk := clock{
		now: func() time.Time {
			reads++
			if reads == 1 {
				id.SetMaxBacktrackWait(0)
				id.SetNTPServer("new")
			} else if reads > 2 {
				t.Fatal("rollback retry kept waiting after the wait limit was set to zero")
			}
			return now.Add(-time.Millisecond)
		},
		network: func(server string) (time.Time, error) {
			queried = server
			return now, nil
		},
	}
	next := id.generate(id3TimeBits, time.Millisecond, clk)
	if queried != "new" {
		t.Fatalf("rollback retry queried NTP server %q, want new", queried)
	}
	if next != first+1 {
		t.Fatalf("ID after NTP recovery = %d, want %d", next, first+1)
	}
}
