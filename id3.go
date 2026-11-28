package goid

import "time"

const id3TimeBits = 42

// ID3 generates IDs with a 42- or 43-bit Unix timestamp in milliseconds.
// Its zero value uses 42 timestamp bits. An ID3 must not be copied after first use.
type ID3 struct{ generator }

func NewID3() *ID3 { return &ID3{} }

var _id3 = NewID3()

func GetID3() *ID3  { return _id3 }
func GenID3() int64 { return _id3.Generate() }

func ResolveID3(id int64, oid *ID3) (timestamp int64, counter uint16) {
	ts, count := oid.resolve(id, id3TimeBits)
	return ts, uint16(count)
}

func (i *ID3) Generate() int64 {
	return i.generate(id3TimeBits, time.Millisecond, systemClock)
}

func (i *ID3) SetDelta(d uint16)       { i.setDelta(id3TimeBits, uint32(d)) }
func (i *ID3) GetDelta() uint16        { return uint16(i.generator.GetDelta()) }
func (i *ID3) SetRandomDelta(r uint16) { i.setRandomDelta(id3TimeBits, uint32(r)) }
func (i *ID3) GetRandomDelta() uint16  { return uint16(i.generator.GetRandomDelta()) }
func (i *ID3) SetNode(node uint16, nodeBits uint8) {
	i.setNode(id3TimeBits, uint32(node), nodeBits)
}

func (i *ID3) GetNode() (node uint16, nodeBits uint8) {
	n, bits := i.generator.GetNode()
	return uint16(n), bits
}

func (i *ID3) SetBits(bits uint8) {
	if bits != 42 && bits != 43 {
		panic("bits is invalid")
	}
	i.update(func(c *config) {
		if c.started && bits != c.timeBits(id3TimeBits) {
			panic("cannot change timestamp bits after generation starts")
		}
		c.customTimeBits = bits
		c.validateLayout(id3TimeBits)
	})
}
