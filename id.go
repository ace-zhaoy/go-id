package goid

import "time"

const idTimeBits = 32

// ID generates IDs with a 32-bit Unix timestamp in seconds.
// Its zero value is ready to use. An ID must not be copied after first use.
type ID struct{ generator }

func NewID() *ID { return &ID{} }

var _id = NewID()

func GetID() *ID   { return _id }
func GenID() int64 { return _id.Generate() }

func ResolveID(id int64, oid *ID) (timestamp int64, counter uint32) {
	return oid.resolve(id, idTimeBits)
}

func (i *ID) Generate() int64 {
	return i.generate(idTimeBits, time.Second, systemClock)
}

func (i *ID) SetDelta(d uint32)       { i.setDelta(idTimeBits, d) }
func (i *ID) SetRandomDelta(r uint32) { i.setRandomDelta(idTimeBits, r) }
func (i *ID) SetNode(node uint32, nodeBits uint8) {
	i.setNode(idTimeBits, node, nodeBits)
}
