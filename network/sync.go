package network

import (
	"encoding/json"
	"io"
	"net/http"
	"patricia-merkle-go/state"
)

type Server struct {
	State *state.StateManager
}

func NewServer(st *state.StateManager) *Server {
	return &Server{State: st}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/state/root", s.handleRoot)                  
	mux.HandleFunc("/state/key/", s.handleKey)                  
	mux.HandleFunc("/state/put", s.handlePut)                     
	mux.HandleFunc("/sync/compare", s.handleCompare)              
	mux.HandleFunc("/sync/request-prefix", s.handleRequestPrefix) 
	return mux
}

type rootResp struct {
	TrieRoot   string `json:"trie_root"`
	MerkleRoot string `json:"merkle_root"`
	NumKeys    int    `json:"num_keys"`
}

func (s *Server) handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	tr := s.State.Trie.RootHash()
	m := s.State.Merkle()
	resp := rootResp{TrieRoot: tr, MerkleRoot: m.Root, NumKeys: len(m.Leaves)}
	json.NewEncoder(w).Encode(resp)
}

func (s *Server) handleKey(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	key := r.URL.Path[len("/state/key/"):]
	if key == "" {
		http.Error(w, "key required", http.StatusBadRequest)
		return
	}
	value, leaf, proof, root, err := s.State.ProofForKey(key)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(map[string]interface{}{
		"key":       key,
		"value":     string(value),
		"leaf_hash": leaf,
		"proof":     proof,
		"root":      root,
	})
}

type putBody struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

func (s *Server) handlePut(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	body, _ := io.ReadAll(r.Body)
	var pb putBody
	if err := json.Unmarshal(body, &pb); err != nil {
		http.Error(w, "bad body", http.StatusBadRequest)
		return
	}
	s.State.Trie.Put(pb.Key, []byte(pb.Value))
	json.NewEncoder(w).Encode(map[string]string{"ok": "true"})
}

type compareReq struct {
	RemoteTrie   string `json:"remote_trie_root"`
	RemoteMerkle string `json:"remote_merkle_root"`
}

func (s *Server) handleCompare(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var cr compareReq
	if err := json.NewDecoder(r.Body).Decode(&cr); err != nil {
		http.Error(w, "bad body", http.StatusBadRequest)
		return
	}
	localTrie := s.State.Trie.RootHash()
	localMerkle := s.State.Merkle().Root
	eqTrie := (localTrie == cr.RemoteTrie)
	eqMerkle := (localMerkle == cr.RemoteMerkle)
	prefixes := []string{}
	if !eqTrie || !eqMerkle {
		// compute some prefixes from keys
		items := s.State.Trie.AllItems()
		set := map[string]struct{}{}
		for k := range items {
			if len(k) > 0 {
				set[string(k[0])] = struct{}{}
			}
		}
		for p := range set {
			prefixes = append(prefixes, p)
		}
	}
	json.NewEncoder(w).Encode(map[string]interface{}{
		"equal_trie":   eqTrie,
		"equal_merkle": eqMerkle,
		"prefixes":     prefixes,
	})
}

type prefixReq struct {
	Prefix string `json:"prefix"`
}

func (s *Server) handleRequestPrefix(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var pr prefixReq
	if err := json.NewDecoder(r.Body).Decode(&pr); err != nil {
		http.Error(w, "bad body", http.StatusBadRequest)
		return
	}
	items := s.State.Trie.ItemsWithPrefix(pr.Prefix)
	// for each item also give proof
	type entry struct {
		Key   string        `json:"key"`
		Value string        `json:"value"`
		Leaf  string        `json:"leaf"`
		Proof []interface{} `json:"proof"`
	}
	out := []entry{}
	m := s.State.Merkle()
	// need to compute proof for each key
	for k := range items {
		val, leaf, proof, root, err := s.State.ProofForKey(k)
		if err != nil {
			continue
		}
		_ = root
		ps := []interface{}{}
		for _, p := range proof {
			ps = append(ps, map[string]interface{}{"sibling": p.Sibling, "left": p.Left})
		}
		out = append(out, entry{Key: k, Value: string(val), Leaf: leaf, Proof: ps})
	}
	json.NewEncoder(w).Encode(map[string]interface{}{
		"items": out,
		"root":  m.Root,
	})
}
