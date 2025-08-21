# Patricia-Merkle-Go

A Go-based demo for **state synchronization** and **validation** between nodes using **Patricia Trie** and **Merkle Tree** in a DAG structure.

* **Patricia Trie:** Efficient key-value storage for **state synchronization**.
* **Merkle Tree:** Cryptographic verification for **state validation**.

---

## Project Structure

```
patricia-merkle-go/
├── cmd/
│   └── main.go         # Node server demo (run on different ports)
├── pkg/
│   ├── patricia/
│   │   └── trie.go     # Patricia Trie implementation
│   ├── merkle/
│   │   └── merkle.go   # Merkle tree + proof generation
│   ├── state/
│   │   └── state.go    # trie -> merkle leaves
│   └── network/
│       └── sync.go     # Simulation of two nodes syncing via Patricia Trie
├── go.mod
└── README.md
```

## Features

* Insert key/value pairs into a Patricia Trie.
* Compute the Merkle root of the current state.
* Compare trie roots between nodes to detect missing data.
* Request missing prefixes and sync only relevant key/value pairs.
* Validate state integrity using Merkle root and leaf hashes.
* Fully API-driven workflow for adding, comparing, and syncing data.

### 1. Clone the repository

```bash
git clone https://github.com/Vigneshboobathy/patricia-merkle-go.git
```
### 2. Run nodes

**Node A (port 8001)**

```bash
cd cmd
go run . 8001
```

**Node B (port 8002)**

```bash
go run . 8002
```

### 3. Add state to Node A

```bash
# Add key user1
curl -X POST -H "Content-Type: application/json" \
  -d '{"key":"user1","value":"100"}' \
  http://localhost:8001/state/put

# Add key user2
curl -X POST -H "Content-Type: application/json" \
  -d '{"key":"user2","value":"200"}' \
  http://localhost:8001/state/put
```

### 4. Check roots on Node A

```bash
curl http://localhost:8001/state/root
```

**Response:**

```json
{
  "trie_root": "<trie_root_hash>",
  "merkle_root": "<merkle_root_hash>",
  "num_keys": 2
}
```
### 5. Compare roots on Node B

```bash
curl -X POST -H "Content-Type: application/json" \
  -d '{"remote_trie_root":"<trie_root_hash>","remote_merkle_root":"<merkle_root_hash>"}' \
  http://localhost:8002/sync/compare
```

* **Expected response** (Node B empty):

```json
{
  "equal_trie": false,
  "equal_merkle": false,
  "prefixes": ["u"]
}
```

### 6. Request missing keys from Node A

```bash
curl -X POST -H "Content-Type: application/json" \
  -d '{"prefix":"u"}' \
  http://localhost:8001/sync/request-prefix
```

* **Response:** key/value pairs + leaf hashes for validation.

### 7. Insert missing keys into Node B

For each returned item:

```bash
curl -X POST -H "Content-Type: application/json" \
  -d '{"key":"user1","value":"100"}' \
  http://localhost:8002/state/put
```

Repeat for all items returned by the prefix request.

---

### 8. Verify Node B roots

```bash
curl http://localhost:8002/state/root
```

* Trie root and Merkle root should now match Node A.
* Nodes are fully synced and validated.


## How It Works

1. **Patricia Trie**

   * Stores key/value pairs compactly.
   * Generates a **trie root** for quick comparison.
   * Returns missing prefixes to efficiently sync state between nodes.

2. **Merkle Tree**

   * Computes **Merkle root** over the trie leaves.
   * Provides **proofs for each leaf** to verify integrity.
   * Ensures that synced state is **tamper-proof**.

## API Endpoints

| Method | Endpoint               | Description                                  |
| ------ | ---------------------- | -------------------------------------------- |
| POST   | `/state/put`           | Insert key/value pair                        |
| GET    | `/state/root`          | Get current trie + merkle root               |
| POST   | `/sync/compare`        | Compare remote trie/merkle roots             |
| POST   | `/sync/request-prefix` | Request missing key/value pairs for a prefix |


## Notes

* No seed data is required; nodes can start empty.
* Add state dynamically via `/state/put`.
* Nodes sync only the **missing keys**, making it efficient for large state sets.
* Merkle validation ensures data integrity across nodes.
