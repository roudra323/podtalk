package op

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"slices"
)

// Hash returns a fingerprint of the operation. Approvals are bound to it, so an
// operation that changes after the user approved it no longer matches.
func (o Operation) Hash() string {
	sum := sha256.Sum256(o.canonical())
	return hex.EncodeToString(sum[:])
}

// canonical writes the operation as bytes, always in the same order. Each value
// starts with its length, so text cannot move from one field to the next
// without changing the result.
func (o Operation) canonical() []byte {
	var out []byte
	add := func(value string) {
		out = fmt.Appendf(out, "%d:%s,", len(value), value)
	}

	add(string(o.Backend))
	add(o.Verb)
	add(o.Group)
	add(o.Version)
	add(o.Resource)
	add(o.Namespace)
	add(o.Name)
	add(string(o.Body))
	// Go visits a map in random order, so sort the keys first.
	for _, key := range slices.Sorted(maps.Keys(o.Options)) {
		add(key)
		add(o.Options[key])
	}
	return out
}
