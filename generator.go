package goid

import (
	"crypto/rand"
	"math/big"
	"sync/atomic"
	"time"

	"github.com/beevik/ntp"
)

// MaxBits is the total number of bits available to an ID.
const MaxBits = 53

type clock struct {
	now     func() time.Time
	network func(string) (time.Time, error)
}

var systemClock = clock{now: time.Now, network: ntp.Time}

type config struct {
	maxBacktrackWait time.Duration
	ntpServer        string
	delta            uint32
	randomDelta      uint32
	node             uint32
	nodeBits         uint8
	customTimeBits   uint8
	started          bool
}

var defaultConfig = config{delta: 1, maxBacktrackWait: 3 * time.Second}

func (c *config) timeBits(defaultBits uint8) uint8 {
	if c.customTimeBits != 0 {
		return c.customTimeBits
	}
	return defaultBits
}

func mask(bits uint8) uint32 { return 1<<bits - 1 }

func (c *config) counterMask(defaultBits uint8) uint32 {
	return mask(MaxBits - c.timeBits(defaultBits) - c.nodeBits)
}

func (c *config) validateLayout(defaultBits uint8) {
	if c.nodeBits == 1 || c.nodeBits > MaxBits-c.timeBits(defaultBits)-2 || c.node > mask(c.nodeBits) {
		panic("node or nodeBits is invalid")
	}
	if max := c.counterMask(defaultBits); c.delta > max || c.randomDelta > max {
		panic("delta does not fit in counter bits")
	}
}

func (c *config) step() uint32 {
	if c.randomDelta == 0 {
		return c.delta
	}
	n, err := rand.Int(rand.Reader, big.NewInt(int64(c.randomDelta)))
	if err != nil {
		panic(err)
	}
	return uint32(n.Uint64()) + 1
}

type generator struct {
	last atomic.Int64
	cfg  atomic.Pointer[config]
}

func orDefault(c *config) *config {
	if c == nil {
		return &defaultConfig
	}
	return c
}

// Publish the whole configuration so a generator never mixes two layouts.
func (g *generator) update(change func(*config)) *config {
	for {
		old := g.cfg.Load()
		next := *orDefault(old)
		change(&next)
		if g.cfg.CompareAndSwap(old, &next) {
			return &next
		}
	}
}

func timestamp(t time.Time, unit time.Duration, bits uint8) int64 {
	ts := t.Unix()
	if unit == time.Millisecond {
		ts = t.UnixMilli()
	}
	if ts < 0 || ts >= 1<<bits {
		panic("timestamp out of range")
	}
	return ts
}

func (g *generator) generate(defaultBits uint8, unit time.Duration, clock clock) int64 {
	var waitStart time.Time
	for {
		old := g.last.Load()
		c := orDefault(g.cfg.Load())
		if !c.started {
			c = g.update(func(c *config) { c.started = true })
		}
		bits := c.timeBits(defaultBits)
		shift := MaxBits - bits
		counterBits := shift - c.nodeBits
		counterMask := mask(counterBits)
		previous := old >> shift
		ts := timestamp(clock.now(), unit, bits)
		if ts < previous {
			if time.Duration(previous-ts)*unit <= c.maxBacktrackWait &&
				(waitStart.IsZero() || time.Since(waitStart) < c.maxBacktrackWait) {
				if waitStart.IsZero() {
					waitStart = time.Now()
				}
				time.Sleep(time.Millisecond)
				continue
			}
			if c.ntpServer == "" {
				panic("ntp server not set")
			}
			t, err := clock.network(c.ntpServer)
			if err != nil {
				panic(err)
			}
			ts = timestamp(t, unit, bits)
			if ts < previous {
				panic("ntp time error")
			}
		}

		count := c.step()
		if ts == previous {
			count += uint32(old) & counterMask
			if count > counterMask {
				time.Sleep(time.Millisecond)
				continue
			}
		}
		id := ts<<shift | int64(c.node)<<counterBits | int64(count)
		if g.last.CompareAndSwap(old, id) {
			return id
		}
	}
}

func (g *generator) resolve(id int64, defaultBits uint8) (int64, uint32) {
	c := orDefault(g.cfg.Load())
	return id >> (MaxBits - c.timeBits(defaultBits)), uint32(id) & c.counterMask(defaultBits)
}

func (g *generator) setDelta(defaultBits uint8, d uint32) {
	g.update(func(c *config) {
		if d == 0 || d > c.counterMask(defaultBits) {
			panic("delta too large or invalid")
		}
		c.delta = d
	})
}

func (g *generator) GetDelta() uint32 {
	return orDefault(g.cfg.Load()).delta
}

func (g *generator) setRandomDelta(defaultBits uint8, r uint32) {
	g.update(func(c *config) {
		if r == 0 || r > c.counterMask(defaultBits) {
			panic("random delta too large or invalid")
		}
		c.randomDelta = r
	})
}

func (g *generator) GetRandomDelta() uint32 {
	return orDefault(g.cfg.Load()).randomDelta
}

func (g *generator) setNode(defaultBits uint8, node uint32, nodeBits uint8) {
	g.update(func(c *config) {
		if c.started && (node != c.node || nodeBits != c.nodeBits) {
			panic("cannot change node after generation starts")
		}
		c.node, c.nodeBits = node, nodeBits
		c.validateLayout(defaultBits)
	})
}

func (g *generator) GetNode() (node uint32, nodeBits uint8) {
	c := orDefault(g.cfg.Load())
	return c.node, c.nodeBits
}

func (g *generator) SetMaxBacktrackWait(d time.Duration) {
	if d < 0 {
		panic("invalid maxBacktrackWait")
	}
	g.update(func(c *config) { c.maxBacktrackWait = d })
}

func (g *generator) GetMaxBacktrackWait() time.Duration {
	return orDefault(g.cfg.Load()).maxBacktrackWait
}

func (g *generator) SetNTPServer(s string) {
	g.update(func(c *config) { c.ntpServer = s })
}

func (g *generator) GetNTPServer() string {
	return orDefault(g.cfg.Load()).ntpServer
}
