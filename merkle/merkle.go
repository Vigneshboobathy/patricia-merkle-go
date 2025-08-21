package merkle

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"sort"
)

// Build a binary merkle tree
type NodeHash = string

func hashBytes(b []byte) []byte {
	h := sha256.Sum256(b)
	return h[:]
}

func HashLeaf(key string, value []byte) NodeHash {
	h := hashBytes(append(append([]byte(key), 0), value...))
	return hex.EncodeToString(h)
}

func HashInner(left, right NodeHash) NodeHash {
	lb, _ := hex.DecodeString(left)
	rb, _ := hex.DecodeString(right)
	h := hashBytes(append(lb, rb...))
	return hex.EncodeToString(h)
}

// Merkle tree struct for storing leaves and root
type Merkle struct {
	Leaves []NodeHash
	Root   NodeHash
}

// BuildMerkle builds merkle tree from a map of key->value
func BuildMerkle(kv map[string][]byte) *Merkle {
	keys := make([]string, 0, len(kv))
	for k := range kv {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	leaves := make([]NodeHash, len(keys))
	for i, k := range keys {
		leaves[i] = HashLeaf(k, kv[k])
	}
	root := computeRoot(leaves)
	return &Merkle{Leaves: leaves, Root: root}
}

func computeRoot(leaves []NodeHash) NodeHash {
	if len(leaves) == 0 {
		empty := sha256.Sum256([]byte{})
		return hex.EncodeToString(empty[:])
	}
	level := leaves
	for len(level) > 1 {
		var next []NodeHash
		for i := 0; i < len(level); i += 2 {
			if i+1 < len(level) {
				next = append(next, HashInner(level[i], level[i+1]))
			} else {
				// duplicate last
				next = append(next, HashInner(level[i], level[i]))
			}
		}
		level = next
	}
	return level[0]
}

// for a key, return leaf index and sibling hashes upward.
type ProofStep struct {
	Sibling string
	Left    bool
}

func (m *Merkle) ProveByIndex(i int) ([]ProofStep, error) {
	n := len(m.Leaves)
	if i < 0 || i >= n {
		return nil, errors.New("index out of range")
	}
	// Build levels
	level := make([]NodeHash, len(m.Leaves))
	copy(level, m.Leaves)
	var proof []ProofStep
	idx := i
	for len(level) > 1 {
		var next []NodeHash
		for j := 0; j < len(level); j += 2 {
			var left = level[j]
			var right NodeHash
			if j+1 < len(level) {
				right = level[j+1]
			} else {
				right = left
			}
			next = append(next, HashInner(left, right))

			if idx == j || idx == j+1 {
				if idx == j { 
					proof = append(proof, ProofStep{Sibling: right, Left: false})
				} else { 
					proof = append(proof, ProofStep{Sibling: left, Left: true})
				}
				idx = len(next) - 1 
			}
		}
		level = next
	}
	return proof, nil
}

// Verify proof given leaf hash and proof steps and claimed root
func VerifyProof(leaf NodeHash, proof []ProofStep, claimedRoot NodeHash) bool {
	cur := leaf
	for _, s := range proof {
		if s.Left {
			cur = HashInner(s.Sibling, cur)
		} else {
			cur = HashInner(cur, s.Sibling)
		}
	}
	return cur == claimedRoot
}
