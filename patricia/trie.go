package patricia

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"sync"
)

type Trie struct {
	mu   sync.RWMutex
	data map[string][]byte
}

func New() *Trie {
	return &Trie{
		data: make(map[string][]byte),
	}
}

func (t *Trie) Put(key string, value []byte) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.data[key] = value
}

func (t *Trie) Get(key string) ([]byte, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	v, ok := t.data[key]
	return v, ok
}

func (t *Trie) KeysWithPrefix(prefix string) []string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	var out []string
	for k := range t.data {
		if len(k) >= len(prefix) && k[:len(prefix)] == prefix {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

func (t *Trie) ItemsWithPrefix(prefix string) map[string][]byte {
	t.mu.RLock()
	defer t.mu.RUnlock()
	out := make(map[string][]byte)
	for k, v := range t.data {
		if len(k) >= len(prefix) && k[:len(prefix)] == prefix {
			out[k] = v
		}
	}
	return out
}

// Simple deterministic "trie root": hash of sorted key||value list.
func (t *Trie) RootHash() string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	keys := make([]string, 0, len(t.data))
	for k := range t.data {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	h := sha256.New()
	for _, k := range keys {
		h.Write([]byte(k))
		h.Write([]byte{0})
		h.Write(t.data[k])
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Dump all key/value pairs (for merkle building)
func (t *Trie) AllItems() map[string][]byte {
	t.mu.RLock()
	defer t.mu.RUnlock()
	out := make(map[string][]byte, len(t.data))
	for k, v := range t.data {
		out[k] = v
	}
	return out
}
