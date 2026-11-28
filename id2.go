package goid

import "time"

const id2TimeBits = 33

// ID2 generates IDs with a 33-bit Unix timestamp in seconds.
// Its zero value is ready to use. An ID2 must not be copied after first use.
type ID2 struct{ generator }

func NewID2() *ID2 { return &ID2{} }

var _id2 = NewID2()

func GetID2() *ID2  { return _id2 }
func GenID2() int64 { return _id2.Generate() }

func ResolveID2(id int64, oid *ID2) (timestamp int64, counter uint32) {
	return oid.resolve(id, id2TimeBits)
}

func (i *ID2) Generate() int64 {
	return i.generate(id2TimeBits, time.Second, systemClock)
}

func (i *ID2) SetDelta(d uint32)       { i.setDelta(id2TimeBits, d) }
func (i *ID2) SetRandomDelta(r uint32) { i.setRandomDelta(id2TimeBits, r) }
func (i *ID2) SetNode(node uint32, nodeBits uint8) {
	i.setNode(id2TimeBits, node, nodeBits)
}
