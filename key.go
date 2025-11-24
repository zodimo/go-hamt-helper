package hamthelper

import (
	"hash/fnv"

	"github.com/raviqqe/hamt/v2"
)

var _ hamt.Entry[TestStringKey] = (*TestStringKey)(nil)

// TestStringKey implements hamt.Entry for string keys
type TestStringKey string

// Hash returns a hash value for the string key
func (k TestStringKey) Hash() uint32 {
	h := fnv.New32a()
	h.Write([]byte(k))
	return h.Sum32()
}

// Equal checks if this key equals another StringKey
func (k TestStringKey) Equal(other TestStringKey) bool {
	return k == other
}
