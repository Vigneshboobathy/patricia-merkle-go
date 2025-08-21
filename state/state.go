package state

import (
	"patricia-merkle-go/merkle"
	"patricia-merkle-go/patricia"
)

// convert trie -> merkle leaves and produce proofs.
type StateManager struct {
	Trie *patricia.Trie
}

func New(trie *patricia.Trie) *StateManager {
	return &StateManager{Trie: trie}
}

func (s *StateManager) Merkle() *merkle.Merkle {
	items := s.Trie.AllItems()
	return merkle.BuildMerkle(items)
}

// For a key, get value and a proof (index + steps + claimed root).
func (s *StateManager) ProofForKey(key string) (value []byte, leafHash string, proof []merkle.ProofStep, root string, err error) {
	items := s.Trie.AllItems()

	m := merkle.BuildMerkle(items)
	leaf := merkle.HashLeaf(key, items[key])
	var idx = -1
	for i, h := range m.Leaves {
		if h == leaf {
			idx = i
			break
		}
	}
	if idx == -1 {
		return nil, "", nil, m.Root, ErrKeyNotFound
	}
	proof, _ = m.ProveByIndex(idx)
	return items[key], leaf, proof, m.Root, nil
}

var ErrKeyNotFound = &KeyNotFoundError{}

type KeyNotFoundError struct{}

func (e *KeyNotFoundError) Error() string { return "key not found" }
